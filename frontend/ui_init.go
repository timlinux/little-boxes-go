package frontend

import (
	"fmt"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/timlinux/little-boxes/backend"
	"github.com/timlinux/little-boxes/frontend/physics"
)

// NewTcellUI creates a new tcell-based UI with braille rendering
func NewTcellUI(client *Client, engine *backend.Engine) (*TcellUI, error) {
	screen, err := tcell.NewScreen()
	if err != nil {
		return nil, fmt.Errorf("failed to create screen: %w", err)
	}

	if err := screen.Init(); err != nil {
		return nil, fmt.Errorf("failed to initialize screen: %w", err)
	}

	screen.SetStyle(styleDefault)
	screen.EnableMouse()
	screen.Clear()

	useLocal := engine != nil
	config := backend.DefaultConfig()

	// Get terminal size
	w, h := screen.Size()

	// Game area (leave room for HUD)
	gameAreaX := 1
	gameAreaY := 3
	gameAreaWidth := w - 2
	gameAreaHeight := h - 6

	// Adjust config for physics world
	// Braille gives us 2x4 subcell resolution
	config.ViewportWidth = float64(gameAreaWidth * 2)
	config.ViewportHeight = float64(gameAreaHeight * 4)

	ui := &TcellUI{
		screen:         screen,
		client:         client,
		engine:         engine,
		useLocal:       useLocal,
		config:         config,
		running:        true,
		currentScreen:  UIScreenMenu,
		menuIndex:      0,
		menuItems:      []string{"Play vs Computer", "Play vs Human", "Quit"},
		lastUpdate:     time.Now(),
		frameRate:      time.Second / 30, // 30 FPS
		gameAreaX:      gameAreaX,
		gameAreaY:      gameAreaY,
		gameAreaWidth:  gameAreaWidth,
		gameAreaHeight: gameAreaHeight,
		player1Energy:  1.0,
		player2Energy:  1.0,
		starsPerRound:  config.StarsPerRound,
		starIDs:        make([]string, 0),
		gameMode:       GameModeVsHuman,
		aiDifficulty:   0.7, // Default to medium-hard
	}

	// Initialize braille canvas for game area
	ui.canvas = NewBrailleCanvas(gameAreaWidth, gameAreaHeight)

	// Initialize physics world
	ui.physics = physics.NewWorld(config.ViewportWidth, config.ViewportHeight)
	ui.physics.InitializePlayers(config)

	// Initialize audio manager
	ui.audio = NewAudioManager()

	return ui, nil
}

// Run starts the main UI loop
func (ui *TcellUI) Run() error {
	defer ui.screen.Fini()

	// Start game loop in goroutine
	go ui.gameLoop()

	// Event loop
	for ui.running {
		ev := ui.screen.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventResize:
			ui.handleResize()

		case *tcell.EventKey:
			ui.handleKeyEvent(ev)

		case *tcell.EventMouse:
			ui.handleMouseEvent(ev)
		}
	}

	return nil
}

func (ui *TcellUI) handleResize() {
	ui.screen.Sync()
	w, h := ui.screen.Size()

	ui.gameAreaWidth = w - 2
	ui.gameAreaHeight = h - 6

	ui.config.ViewportWidth = float64(ui.gameAreaWidth * 2)
	ui.config.ViewportHeight = float64(ui.gameAreaHeight * 4)

	ui.canvas = NewBrailleCanvas(ui.gameAreaWidth, ui.gameAreaHeight)
	ui.physics = physics.NewWorld(ui.config.ViewportWidth, ui.config.ViewportHeight)
	ui.physics.InitializePlayers(ui.config)
}

// Close cleans up resources
func (ui *TcellUI) Close() {
	ui.running = false
	if ui.audio != nil {
		ui.audio.Close()
	}
	ui.screen.Fini()
}
