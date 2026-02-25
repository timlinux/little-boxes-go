package backend

import (
	"math"
	"math/rand"
	"time"
)

// MovementPattern defines how a star moves
type MovementPattern int

const (
	PatternSineWave MovementPattern = iota
	PatternErratic
	PatternZigzag
)

// Position represents a 2D position
type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// Velocity represents 2D movement
type Velocity struct {
	DX float64 `json:"dx"`
	DY float64 `json:"dy"`
}

// Star represents a collectable star in the game
type Star struct {
	ID              string          `json:"id"`
	Position        Position        `json:"position"`
	Velocity        Velocity        `json:"velocity"`
	Pattern         MovementPattern `json:"pattern"`
	SpawnTime       time.Time       `json:"spawn_time"`
	Scale           float64         `json:"scale"`
	PulsePhase      float64         `json:"pulse_phase"`
	PulsePeriod     float64         `json:"pulse_period"` // 0.5 to 2.0 seconds
	IsSolid         bool            `json:"is_solid"`     // Becomes solid after 5 seconds
	PatternPhase    float64         `json:"pattern_phase"`
	PatternAmplitude float64        `json:"pattern_amplitude"`
}

// NewStar creates a new star at a random position
func NewStar(id string, viewportWidth, viewportHeight float64) *Star {
	// Random position at top of screen
	x := rand.Float64() * viewportWidth
	y := 0.0

	// Random velocity pointing downward with some horizontal component
	dx := (rand.Float64() - 0.5) * 100
	dy := rand.Float64()*50 + 50 // Always moving down

	// Random movement pattern
	patterns := []MovementPattern{PatternSineWave, PatternErratic, PatternZigzag}
	pattern := patterns[rand.Intn(len(patterns))]

	return &Star{
		ID:              id,
		Position:        Position{X: x, Y: y},
		Velocity:        Velocity{DX: dx, DY: dy},
		Pattern:         pattern,
		SpawnTime:       time.Now(),
		Scale:           1.0,
		PulsePhase:      rand.Float64() * 2 * math.Pi,
		PulsePeriod:     rand.Float64()*1.5 + 0.5, // 0.5 to 2.0 seconds
		IsSolid:         false,
		PatternPhase:    0,
		PatternAmplitude: rand.Float64()*30 + 20,
	}
}

// Update updates the star's position based on its movement pattern
func (s *Star) Update(dt float64, viewportWidth, viewportHeight float64) {
	// Update pulse
	s.PulsePhase += dt * 2 * math.Pi / s.PulsePeriod
	s.Scale = 1.0 + 0.3*math.Sin(s.PulsePhase) // Scale varies from 0.7 to 1.3

	// Check if star should become solid (after 5 seconds)
	elapsed := time.Since(s.SpawnTime).Seconds()
	if elapsed > 5 && !s.IsSolid {
		s.IsSolid = true
	}

	// Update position based on pattern
	s.PatternPhase += dt

	switch s.Pattern {
	case PatternSineWave:
		// Oscillate perpendicular to direction of travel
		offset := math.Sin(s.PatternPhase*2) * s.PatternAmplitude * dt
		s.Position.X += s.Velocity.DX*dt + offset
		s.Position.Y += s.Velocity.DY * dt

	case PatternErratic:
		// Random direction changes
		if rand.Float64() < 0.1 { // 10% chance per update
			s.Velocity.DX += (rand.Float64() - 0.5) * 50
			s.Velocity.DY += (rand.Float64() - 0.5) * 20
		}
		s.Position.X += s.Velocity.DX * dt
		s.Position.Y += s.Velocity.DY * dt

	case PatternZigzag:
		// Periodic direction reversals
		if int(s.PatternPhase*2)%2 == 0 {
			s.Position.X += math.Abs(s.Velocity.DX) * dt
		} else {
			s.Position.X -= math.Abs(s.Velocity.DX) * dt
		}
		s.Position.Y += s.Velocity.DY * dt
	}

	// Bounce off edges
	if s.Position.X < 0 {
		s.Position.X = 0
		s.Velocity.DX = -s.Velocity.DX
		s.changePattern()
	}
	if s.Position.X > viewportWidth {
		s.Position.X = viewportWidth
		s.Velocity.DX = -s.Velocity.DX
		s.changePattern()
	}
}

func (s *Star) changePattern() {
	patterns := []MovementPattern{PatternSineWave, PatternErratic, PatternZigzag}
	s.Pattern = patterns[rand.Intn(len(patterns))]
}

// ShouldExplode returns true if the star has been alive for 10+ seconds
func (s *Star) ShouldExplode() bool {
	return time.Since(s.SpawnTime).Seconds() > 10
}

// Player represents a player in the game
type Player struct {
	ID            int      `json:"id"`
	Position      Position `json:"position"`
	Score         int      `json:"score"`
	BaseHealth    float64  `json:"base_health"` // 0.0 to 1.0
	Scale         float64  `json:"scale"`
	Rotation      float64  `json:"rotation"`
	IsOnHomeBase  bool     `json:"is_on_home_base"`
	CornerRadius  float64  `json:"corner_radius"` // Rounded when away from base
	Color         string   `json:"color"`
}

// NewPlayer creates a new player
func NewPlayer(id int, startX, startY float64, color string) *Player {
	return &Player{
		ID:           id,
		Position:     Position{X: startX, Y: startY},
		Score:        0,
		BaseHealth:   1.0,
		Scale:        1.0,
		Rotation:     0,
		IsOnHomeBase: true,
		CornerRadius: 0, // Square corners on home base
		Color:        color,
	}
}

// UpdateScale adjusts player scale based on score
func (p *Player) UpdateScale() {
	if p.Score < 20 {
		// Grow larger as score approaches 20
		p.Scale = 1.0 + float64(p.Score)*0.05
	} else {
		// Shrink as score exceeds 20
		p.Scale = math.Max(0.5, 2.0-float64(p.Score-20)*0.02)
	}
}

// GameState represents the current state of the game
type GameState struct {
	Players           []*Player `json:"players"`
	Stars             []*Star   `json:"stars"`
	Round             int       `json:"round"`
	StarsCollected    int       `json:"stars_collected"`
	StarsPerRound     int       `json:"stars_per_round"`
	SpawnInterval     float64   `json:"spawn_interval"`     // Current spawn rate
	BaseDepletionRate float64   `json:"base_depletion_rate"`
	ViewportWidth     float64   `json:"viewport_width"`
	ViewportHeight    float64   `json:"viewport_height"`
	State             GamePhase `json:"state"`
	Winner            int       `json:"winner"` // Player ID of winner, 0 if none
	LastUpdate        time.Time `json:"last_update"`
}

// GamePhase represents the current phase of the game
type GamePhase int

const (
	PhaseMenu GamePhase = iota
	PhasePlaying
	PhaseCelebration
	PhaseGameOver
)

func (p GamePhase) String() string {
	switch p {
	case PhaseMenu:
		return "menu"
	case PhasePlaying:
		return "playing"
	case PhaseCelebration:
		return "celebration"
	case PhaseGameOver:
		return "game_over"
	default:
		return "unknown"
	}
}

// MarshalJSON implements custom JSON marshaling for GamePhase
func (p GamePhase) MarshalJSON() ([]byte, error) {
	return []byte(`"` + p.String() + `"`), nil
}

// HomeBase represents a player's home base
type HomeBase struct {
	PlayerID int      `json:"player_id"`
	Position Position `json:"position"`
	Width    float64  `json:"width"`
	Height   float64  `json:"height"`
}

// Contains checks if a position is within the home base
func (h *HomeBase) Contains(pos Position) bool {
	return pos.X >= h.Position.X &&
		pos.X <= h.Position.X+h.Width &&
		pos.Y >= h.Position.Y &&
		pos.Y <= h.Position.Y+h.Height
}

// GameConfig holds game configuration
type GameConfig struct {
	ViewportWidth       float64 `json:"viewport_width"`
	ViewportHeight      float64 `json:"viewport_height"`
	StarsPerRound       int     `json:"stars_per_round"`
	InitialSpawnRate    float64 `json:"initial_spawn_rate"`    // Seconds between spawns
	MinSpawnRate        float64 `json:"min_spawn_rate"`        // Minimum spawn interval
	SpawnRateDecrement  float64 `json:"spawn_rate_decrement"`  // How much faster per star
	BaseDepletionRate   float64 `json:"base_depletion_rate"`   // Health lost per second
	StarCollectionValue float64 `json:"star_collection_value"` // Base health restored per star
	PlayerSize          float64 `json:"player_size"`
	StarSize            float64 `json:"star_size"`
	HomeBaseWidth       float64 `json:"home_base_width"`
	HomeBaseHeight      float64 `json:"home_base_height"`
}

// DefaultConfig returns the default game configuration
func DefaultConfig() GameConfig {
	return GameConfig{
		ViewportWidth:       800,
		ViewportHeight:      600,
		StarsPerRound:       30,
		InitialSpawnRate:    2.0,
		MinSpawnRate:        0.3,
		SpawnRateDecrement:  0.05,
		BaseDepletionRate:   0.03,
		StarCollectionValue: 0.1,
		PlayerSize:          40,
		StarSize:            20,
		HomeBaseWidth:       100,
		HomeBaseHeight:      80,
	}
}

// GameStats tracks game statistics
type GameStats struct {
	TotalStarsCollected map[int]int     `json:"total_stars_collected"`
	TotalScore          map[int]int     `json:"total_score"`
	GamesPlayed         int             `json:"games_played"`
	Wins                map[int]int     `json:"wins"`
	RoundsCompleted     int             `json:"rounds_completed"`
	HighScores          map[int]int     `json:"high_scores"`
	AverageCollectionDist map[int]float64 `json:"average_collection_distance"`
}

// NewGameStats creates a new stats tracker
func NewGameStats() *GameStats {
	return &GameStats{
		TotalStarsCollected:   make(map[int]int),
		TotalScore:            make(map[int]int),
		GamesPlayed:           0,
		Wins:                  make(map[int]int),
		RoundsCompleted:       0,
		HighScores:            make(map[int]int),
		AverageCollectionDist: make(map[int]float64),
	}
}

// MoveDirection represents input direction
type MoveDirection struct {
	DX float64 `json:"dx"`
	DY float64 `json:"dy"`
}

// PlayerInput represents input from a player
type PlayerInput struct {
	PlayerID  int           `json:"player_id"`
	Direction MoveDirection `json:"direction"`
	Timestamp time.Time     `json:"timestamp"`
}
