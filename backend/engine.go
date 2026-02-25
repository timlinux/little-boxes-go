package backend

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Engine implements the GameAPI interface
type Engine struct {
	mu              sync.RWMutex
	config          GameConfig
	state           *GameState
	stats           *GameStats
	homeBases       []*HomeBase
	lastSpawnTime   time.Time
	starSpawnCount  int
	statsPath       string
}

// NewEngine creates a new game engine
func NewEngine(config GameConfig) *Engine {
	// Determine stats path
	configDir, err := os.UserConfigDir()
	if err != nil {
		configDir = "."
	}
	statsPath := filepath.Join(configDir, "little-boxes", "stats.json")

	e := &Engine{
		config:    config,
		stats:     NewGameStats(),
		statsPath: statsPath,
	}

	e.initializeGame()
	return e
}

func (e *Engine) initializeGame() {
	e.state = &GameState{
		Players:           make([]*Player, 2),
		Stars:             make([]*Star, 0),
		Round:             0,
		StarsCollected:    0,
		StarsPerRound:     e.config.StarsPerRound,
		SpawnInterval:     e.config.InitialSpawnRate,
		BaseDepletionRate: e.config.BaseDepletionRate,
		ViewportWidth:     e.config.ViewportWidth,
		ViewportHeight:    e.config.ViewportHeight,
		State:             PhaseMenu,
		Winner:            0,
		LastUpdate:        time.Now(),
	}

	// Create players
	// Player 1 (Green) - Left side
	e.state.Players[0] = NewPlayer(1, 100, e.config.ViewportHeight-100, "#00FF00")
	// Player 2 (Red) - Right side
	e.state.Players[1] = NewPlayer(2, e.config.ViewportWidth-100, e.config.ViewportHeight-100, "#FF0000")

	// Create home bases
	e.homeBases = []*HomeBase{
		{
			PlayerID: 1,
			Position: Position{X: 0, Y: e.config.ViewportHeight - e.config.HomeBaseHeight},
			Width:    e.config.HomeBaseWidth,
			Height:   e.config.HomeBaseHeight,
		},
		{
			PlayerID: 2,
			Position: Position{X: e.config.ViewportWidth - e.config.HomeBaseWidth, Y: e.config.ViewportHeight - e.config.HomeBaseHeight},
			Width:    e.config.HomeBaseWidth,
			Height:   e.config.HomeBaseHeight,
		},
	}

	e.lastSpawnTime = time.Now()
	e.starSpawnCount = 0
}

// StartGame starts a new game with the given configuration
func (e *Engine) StartGame(config GameConfig) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.config = config
	e.initializeGame()
	e.state.State = PhasePlaying
	e.state.Round = 1
	e.stats.GamesPlayed++

	return nil
}

// StartRound starts a new round
func (e *Engine) StartRound() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.state.State == PhaseGameOver {
		return fmt.Errorf("game is over, cannot start new round")
	}

	e.state.Round++
	e.state.StarsCollected = 0
	e.state.Stars = make([]*Star, 0)
	e.starSpawnCount = 0
	e.lastSpawnTime = time.Now()

	// Increase difficulty each round
	e.state.SpawnInterval = math.Max(e.config.MinSpawnRate,
		e.config.InitialSpawnRate-float64(e.state.Round-1)*e.config.SpawnRateDecrement)
	e.state.BaseDepletionRate = e.config.BaseDepletionRate * float64(e.state.Round)

	// Reset players to home bases
	for i, p := range e.state.Players {
		p.Position = e.homeBases[i].Position
		p.Position.X += e.config.HomeBaseWidth / 2
		p.Position.Y += e.config.HomeBaseHeight / 2
		p.IsOnHomeBase = true
		p.CornerRadius = 0
	}

	e.state.State = PhasePlaying
	return nil
}

// EndRound ends the current round
func (e *Engine) EndRound() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.state.State = PhaseCelebration
	e.stats.RoundsCompleted++

	return nil
}

// ResetGame resets the game to initial state
func (e *Engine) ResetGame() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.initializeGame()
	return nil
}

// MovePlayer moves a player in a direction
func (e *Engine) MovePlayer(playerID int, direction MoveDirection) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if playerID < 1 || playerID > len(e.state.Players) {
		return fmt.Errorf("invalid player ID: %d", playerID)
	}

	player := e.state.Players[playerID-1]

	// Apply movement with speed factor
	speed := 200.0 // Base speed
	player.Position.X += direction.DX * speed * 0.016 // Assuming ~60fps
	player.Position.Y += direction.DY * speed * 0.016

	// Clamp to viewport
	player.Position.X = math.Max(0, math.Min(e.config.ViewportWidth, player.Position.X))
	player.Position.Y = math.Max(0, math.Min(e.config.ViewportHeight, player.Position.Y))

	// Check if on home base
	e.updatePlayerHomeBaseStatus(player)

	return nil
}

// SetPlayerPosition sets a player's position directly (for mouse/touch input)
func (e *Engine) SetPlayerPosition(playerID int, pos Position) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if playerID < 1 || playerID > len(e.state.Players) {
		return fmt.Errorf("invalid player ID: %d", playerID)
	}

	player := e.state.Players[playerID-1]

	// Clamp to viewport
	player.Position.X = math.Max(0, math.Min(e.config.ViewportWidth, pos.X))
	player.Position.Y = math.Max(0, math.Min(e.config.ViewportHeight, pos.Y))

	// Check if on home base
	e.updatePlayerHomeBaseStatus(player)

	return nil
}

func (e *Engine) updatePlayerHomeBaseStatus(player *Player) {
	homeBase := e.homeBases[player.ID-1]
	wasOnBase := player.IsOnHomeBase
	player.IsOnHomeBase = homeBase.Contains(player.Position)

	// Update corner radius based on home base status
	if player.IsOnHomeBase {
		player.CornerRadius = 0 // Square corners on home base
	} else {
		player.CornerRadius = 10 // Rounded corners when away
	}

	// Scale feedback when moving
	if !wasOnBase && !player.IsOnHomeBase {
		player.Scale = 1.1 // Slightly larger when moving
	}
}

// GetGameState returns a snapshot of the current game state
func (e *Engine) GetGameState() *GameState {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Return a copy to prevent external modification
	stateCopy := *e.state

	// Deep copy players
	stateCopy.Players = make([]*Player, len(e.state.Players))
	for i, p := range e.state.Players {
		playerCopy := *p
		stateCopy.Players[i] = &playerCopy
	}

	// Deep copy stars
	stateCopy.Stars = make([]*Star, len(e.state.Stars))
	for i, s := range e.state.Stars {
		starCopy := *s
		stateCopy.Stars[i] = &starCopy
	}

	return &stateCopy
}

// GetConfig returns the current game configuration
func (e *Engine) GetConfig() GameConfig {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.config
}

// GetStats returns the current game statistics
func (e *Engine) GetStats() *GameStats {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Return a copy
	statsCopy := *e.stats
	return &statsCopy
}

// Update updates the game state (called each frame)
func (e *Engine) Update(dt float64) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.state.State != PhasePlaying {
		return nil
	}

	now := time.Now()

	// Spawn new stars if needed
	if e.starSpawnCount < e.config.StarsPerRound {
		if now.Sub(e.lastSpawnTime).Seconds() >= e.state.SpawnInterval {
			e.spawnStar()
			e.lastSpawnTime = now
			e.starSpawnCount++

			// Decrease spawn interval (speed up)
			e.state.SpawnInterval = math.Max(e.config.MinSpawnRate,
				e.state.SpawnInterval-e.config.SpawnRateDecrement)
		}
	}

	// Update stars
	starsToRemove := make([]int, 0)
	for i, star := range e.state.Stars {
		star.Update(dt, e.config.ViewportWidth, e.config.ViewportHeight)

		// Check for explosion
		if star.ShouldExplode() {
			e.handleStarExplosion(star)
			starsToRemove = append(starsToRemove, i)
			continue
		}

		// Check for collection by players
		for _, player := range e.state.Players {
			if !player.IsOnHomeBase && e.checkCollision(player, star) {
				e.collectStar(player, star)
				starsToRemove = append(starsToRemove, i)
				break
			}
		}
	}

	// Remove collected/exploded stars (reverse order)
	for i := len(starsToRemove) - 1; i >= 0; i-- {
		idx := starsToRemove[i]
		e.state.Stars = append(e.state.Stars[:idx], e.state.Stars[idx+1:]...)
	}

	// Update player bases (depletion)
	for _, player := range e.state.Players {
		if !player.IsOnHomeBase {
			player.BaseHealth -= e.state.BaseDepletionRate * dt
			if player.BaseHealth < 0 {
				player.BaseHealth = 0
			}
		}

		// Update rotation
		if player.ID == 1 {
			player.Rotation += dt * 90 // Clockwise
		} else {
			player.Rotation -= dt * 90 // Counter-clockwise
		}

		// Update scale based on score
		player.UpdateScale()
	}

	// Check for game over conditions
	e.checkGameOver()

	// Check for round completion
	if e.state.StarsCollected >= e.config.StarsPerRound && len(e.state.Stars) == 0 {
		e.state.State = PhaseCelebration
		e.stats.RoundsCompleted++
	}

	e.state.LastUpdate = now
	return nil
}

func (e *Engine) spawnStar() {
	id := uuid.New().String()[:8]
	star := NewStar(id, e.config.ViewportWidth, e.config.ViewportHeight)
	e.state.Stars = append(e.state.Stars, star)
}

func (e *Engine) checkCollision(player *Player, star *Star) bool {
	// Simple circle collision
	playerRadius := e.config.PlayerSize * player.Scale / 2
	starRadius := e.config.StarSize * star.Scale / 2

	dx := player.Position.X - star.Position.X
	dy := player.Position.Y - star.Position.Y
	distance := math.Sqrt(dx*dx + dy*dy)

	return distance < (playerRadius + starRadius)
}

func (e *Engine) collectStar(player *Player, star *Star) {
	// Calculate points based on distance from home base
	homeBase := e.homeBases[player.ID-1]
	homeCenter := Position{
		X: homeBase.Position.X + homeBase.Width/2,
		Y: homeBase.Position.Y + homeBase.Height/2,
	}

	dx := player.Position.X - homeCenter.X
	dy := player.Position.Y - homeCenter.Y
	distance := math.Sqrt(dx*dx + dy*dy)

	// Points based on distance (1-5 points)
	maxDistance := math.Sqrt(e.config.ViewportWidth*e.config.ViewportWidth +
		e.config.ViewportHeight*e.config.ViewportHeight)
	points := int(1 + 4*distance/maxDistance)

	player.Score += points
	player.BaseHealth = math.Min(1.0, player.BaseHealth+e.config.StarCollectionValue)
	e.state.StarsCollected++

	// Update stats
	e.stats.TotalStarsCollected[player.ID]++
	e.stats.TotalScore[player.ID] += points
	if player.Score > e.stats.HighScores[player.ID] {
		e.stats.HighScores[player.ID] = player.Score
	}
}

func (e *Engine) handleStarExplosion(star *Star) {
	// Damage players not on home bases
	explosionRadius := e.config.StarSize * 5

	for _, player := range e.state.Players {
		if player.IsOnHomeBase {
			continue // Safe on home base
		}

		dx := player.Position.X - star.Position.X
		dy := player.Position.Y - star.Position.Y
		distance := math.Sqrt(dx*dx + dy*dy)

		if distance < explosionRadius {
			// Damage based on distance (closer = more damage)
			damage := 0.2 * (1 - distance/explosionRadius)
			player.BaseHealth -= damage
			if player.BaseHealth < 0 {
				player.BaseHealth = 0
			}
		}
	}
}

func (e *Engine) checkGameOver() {
	player1Dead := e.state.Players[0].BaseHealth <= 0
	player2Dead := e.state.Players[1].BaseHealth <= 0

	if player1Dead && player2Dead {
		e.state.State = PhaseGameOver
		e.state.Winner = 0 // Draw
	} else if player1Dead {
		// Player 2 wins - give bonus points
		e.state.Players[1].Score += 5
		e.state.State = PhaseGameOver
		e.state.Winner = 2
		e.stats.Wins[2]++
	} else if player2Dead {
		// Player 1 wins - give bonus points
		e.state.Players[0].Score += 5
		e.state.State = PhaseGameOver
		e.state.Winner = 1
		e.stats.Wins[1]++
	}
}

// SaveStats saves the game statistics to disk
func (e *Engine) SaveStats() error {
	e.mu.RLock()
	defer e.mu.RUnlock()

	// Create directory if needed
	dir := filepath.Dir(e.statsPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create stats directory: %w", err)
	}

	data, err := json.MarshalIndent(e.stats, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal stats: %w", err)
	}

	if err := os.WriteFile(e.statsPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write stats: %w", err)
	}

	return nil
}

// LoadStats loads the game statistics from disk
func (e *Engine) LoadStats() error {
	e.mu.Lock()
	defer e.mu.Unlock()

	data, err := os.ReadFile(e.statsPath)
	if err != nil {
		if os.IsNotExist(err) {
			// No stats file yet, that's OK
			return nil
		}
		return fmt.Errorf("failed to read stats: %w", err)
	}

	var stats GameStats
	if err := json.Unmarshal(data, &stats); err != nil {
		return fmt.Errorf("failed to unmarshal stats: %w", err)
	}

	e.stats = &stats
	return nil
}

// GetHomeBases returns the home bases (useful for rendering)
func (e *Engine) GetHomeBases() []*HomeBase {
	e.mu.RLock()
	defer e.mu.RUnlock()

	bases := make([]*HomeBase, len(e.homeBases))
	for i, b := range e.homeBases {
		baseCopy := *b
		bases[i] = &baseCopy
	}
	return bases
}
