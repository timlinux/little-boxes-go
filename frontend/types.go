package frontend

import (
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/timlinux/little-boxes/backend"
	"github.com/timlinux/little-boxes/frontend/physics"
)

// GameMode represents whether playing against human or AI
type GameMode int

const (
	GameModeVsHuman GameMode = iota
	GameModeVsComputer
)

// UIScreen represents the current UI screen
type UIScreen int

const (
	UIScreenMenu UIScreen = iota
	UIScreenPlaying
	UIScreenCelebration
	UIScreenGameOver
)

// TcellUI is the tcell-based terminal user interface with braille subcell rendering
type TcellUI struct {
	screen        tcell.Screen
	client        *Client
	engine        *backend.Engine
	useLocal      bool
	physics       *physics.World
	config        backend.GameConfig
	running       bool
	currentScreen UIScreen
	menuIndex     int
	menuItems     []string
	lastUpdate    time.Time
	frameRate     time.Duration

	// Braille canvas for subcell rendering
	canvas *BrailleCanvas

	// Game area dimensions (in terminal cells)
	gameAreaX      int
	gameAreaY      int
	gameAreaWidth  int
	gameAreaHeight int

	// Player states
	player1Energy float64
	player2Energy float64
	player1Score  int
	player2Score  int
	round         int
	starsCollected int
	starsPerRound  int
	winner        int

	// Energy tick timers (deplete every 100ms when off base)
	player1EnergyTimer float64
	player2EnergyTimer float64

	// Star tracking
	starIDs        []string
	starSpawnTimer float64
	starSpawnCount int

	// AI opponent
	gameMode     GameMode
	aiPlayer     *AIPlayer
	aiDifficulty float64 // 0.0 = easy, 1.0 = hard

	// Mouse click debounce
	lastClickHandled bool

	// Player collision tracking (to prevent repeated collision triggers)
	playersColliding bool

	// Audio manager for sound effects
	audio *AudioManager

	// Track player base state for sound triggers
	player1WasOnBase bool
	player2WasOnBase bool
}
