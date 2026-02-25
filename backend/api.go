package backend

// GameAPI defines the interface for the Little Boxes game engine
// Both the engine implementation and REST client implement this interface
type GameAPI interface {
	// Game lifecycle
	StartGame(config GameConfig) error
	StartRound() error
	EndRound() error
	ResetGame() error

	// Player actions
	MovePlayer(playerID int, direction MoveDirection) error
	SetPlayerPosition(playerID int, pos Position) error

	// Game state
	GetGameState() *GameState
	GetConfig() GameConfig
	GetStats() *GameStats

	// Game updates (called by game loop)
	Update(dt float64) error

	// Persistence
	SaveStats() error
	LoadStats() error
}

// CreateSessionRequest is sent when creating a new game session
type CreateSessionRequest struct {
	Config GameConfig `json:"config,omitempty"`
}

// CreateSessionResponse is returned when a session is created
type CreateSessionResponse struct {
	SessionID string `json:"session_id"`
}

// MovePlayerRequest is sent to move a player
type MovePlayerRequest struct {
	PlayerID  int           `json:"player_id"`
	Direction MoveDirection `json:"direction"`
}

// SetPositionRequest is sent to set player position directly
type SetPositionRequest struct {
	PlayerID int      `json:"player_id"`
	Position Position `json:"position"`
}

// GameStateResponse wraps the game state for API responses
type GameStateResponse struct {
	State *GameState `json:"state"`
}

// StatsResponse wraps the game stats for API responses
type StatsResponse struct {
	Stats *GameStats `json:"stats"`
}

// ConfigResponse wraps the game config for API responses
type ConfigResponse struct {
	Config GameConfig `json:"config"`
}

// ErrorResponse is returned when an API error occurs
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// HealthResponse is returned by the health endpoint
type HealthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	Uptime    int64  `json:"uptime_seconds"`
	Sessions  int    `json:"active_sessions"`
}
