package frontend

import (
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/timlinux/little-boxes/backend"
)

// Screen represents the current screen
type Screen int

const (
	ScreenMenu Screen = iota
	ScreenPlaying
	ScreenGameOver
	ScreenCelebration
)

// TickMsg is sent on each game tick
type TickMsg time.Time

// Model is the Bubble Tea model for the TUI
type Model struct {
	client      *Client
	engine      *backend.Engine // Used in combined mode
	useLocal    bool            // Whether to use local engine

	screen      Screen
	menuIndex   int
	menuItems   []string

	width       int
	height      int

	gameWidth   int
	gameHeight  int

	lastUpdate  time.Time
	tickRate    time.Duration

	player1Keys map[string]backend.MoveDirection
	player2Keys map[string]backend.MoveDirection

	err         error
	quitting    bool
}

// NewModel creates a new TUI model
func NewModel(client *Client, engine *backend.Engine) Model {
	useLocal := engine != nil

	m := Model{
		client:    client,
		engine:    engine,
		useLocal:  useLocal,
		screen:    ScreenMenu,
		menuIndex: 0,
		menuItems: []string{
			"Start Game",
			"Quit",
		},
		gameWidth:  80,
		gameHeight: 24,
		lastUpdate: time.Now(),
		tickRate:   time.Second / 30, // 30 FPS
		player1Keys: map[string]backend.MoveDirection{
			"w": {DX: 0, DY: -1},
			"s": {DX: 0, DY: 1},
			"a": {DX: -1, DY: 0},
			"d": {DX: 1, DY: 0},
		},
		player2Keys: map[string]backend.MoveDirection{
			"up":    {DX: 0, DY: -1},
			"down":  {DX: 0, DY: 1},
			"left":  {DX: -1, DY: 0},
			"right": {DX: 1, DY: 0},
		},
	}

	return m
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.tickCmd(),
	)
}

func (m Model) tickCmd() tea.Cmd {
	return tea.Tick(m.tickRate, func(t time.Time) tea.Msg {
		return TickMsg(t)
	})
}

// Update handles messages
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyPress(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// Calculate game area (leave room for UI elements)
		m.gameWidth = msg.Width - 4
		m.gameHeight = msg.Height - 8
		return m, nil

	case TickMsg:
		return m.handleTick(time.Time(msg))

	case error:
		m.err = msg
		return m, nil
	}

	return m, nil
}

func (m Model) handleKeyPress(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global keys
	switch key {
	case "ctrl+c", "q":
		if m.screen == ScreenMenu {
			m.quitting = true
			return m, tea.Quit
		}
		// In game, q returns to menu
		if m.screen == ScreenPlaying || m.screen == ScreenGameOver || m.screen == ScreenCelebration {
			m.screen = ScreenMenu
			if m.useLocal {
				m.engine.ResetGame()
			} else {
				m.client.ResetGame()
			}
			return m, nil
		}
	}

	switch m.screen {
	case ScreenMenu:
		return m.handleMenuKeys(key)
	case ScreenPlaying:
		return m.handleGameKeys(key)
	case ScreenGameOver, ScreenCelebration:
		return m.handleEndScreenKeys(key)
	}

	return m, nil
}

func (m Model) handleMenuKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		if m.menuIndex > 0 {
			m.menuIndex--
		}
	case "down", "j":
		if m.menuIndex < len(m.menuItems)-1 {
			m.menuIndex++
		}
	case "enter", " ":
		switch m.menuIndex {
		case 0: // Start Game
			m.screen = ScreenPlaying
			config := backend.DefaultConfig()
			config.ViewportWidth = float64(m.gameWidth * 2)  // Each char is ~2 units
			config.ViewportHeight = float64(m.gameHeight * 4) // Each char is ~4 units

			if m.useLocal {
				m.engine.StartGame(config)
			} else {
				m.client.StartGame(config)
			}
		case 1: // Quit
			m.quitting = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m Model) handleGameKeys(key string) (tea.Model, tea.Cmd) {
	// Player 1 controls (WASD)
	if dir, ok := m.player1Keys[key]; ok {
		if m.useLocal {
			m.engine.MovePlayer(1, dir)
		} else {
			m.client.MovePlayer(1, dir)
		}
	}

	// Player 2 controls (Arrow keys)
	if dir, ok := m.player2Keys[key]; ok {
		if m.useLocal {
			m.engine.MovePlayer(2, dir)
		} else {
			m.client.MovePlayer(2, dir)
		}
	}

	return m, nil
}

func (m Model) handleEndScreenKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "enter", " ":
		if m.screen == ScreenCelebration {
			// Start next round
			m.screen = ScreenPlaying
			if m.useLocal {
				m.engine.StartRound()
			} else {
				m.client.StartRound()
			}
		} else {
			// Game over - return to menu
			m.screen = ScreenMenu
			if m.useLocal {
				m.engine.ResetGame()
			} else {
				m.client.ResetGame()
			}
		}
	}
	return m, nil
}

func (m Model) handleTick(t time.Time) (tea.Model, tea.Cmd) {
	if m.screen != ScreenPlaying {
		return m, m.tickCmd()
	}

	dt := t.Sub(m.lastUpdate).Seconds()
	m.lastUpdate = t

	// Update game state
	if m.useLocal {
		m.engine.Update(dt)
	} else {
		m.client.Update(dt)
	}

	// Check for state changes
	state := m.getGameState()
	if state != nil {
		switch state.State {
		case backend.PhaseCelebration:
			m.screen = ScreenCelebration
		case backend.PhaseGameOver:
			m.screen = ScreenGameOver
		}
	}

	return m, m.tickCmd()
}

func (m Model) getGameState() *backend.GameState {
	if m.useLocal {
		return m.engine.GetGameState()
	}
	return m.client.GetGameState()
}

// View renders the model
func (m Model) View() string {
	if m.quitting {
		return "Goodbye!\n"
	}

	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err)
	}

	switch m.screen {
	case ScreenMenu:
		return m.renderMenu()
	case ScreenPlaying:
		return m.renderGame()
	case ScreenGameOver:
		return m.renderGameOver()
	case ScreenCelebration:
		return m.renderCelebration()
	}

	return ""
}

func (m Model) renderMenu() string {
	title := TitleStyle.Width(m.width).Render("╔═══════════════════════╗\n║    LITTLE BOXES       ║\n╚═══════════════════════╝")

	subtitle := SubtitleStyle.Width(m.width).Render("A star-collecting game for two players")

	menu := ""
	for i, item := range m.menuItems {
		cursor := "  "
		style := lipgloss.NewStyle()
		if i == m.menuIndex {
			cursor = "▶ "
			style = MenuSelectedStyle
		}
		menu += cursor + style.Render(item) + "\n"
	}

	menuBox := MenuStyle.Render(menu)
	menuCentered := lipgloss.Place(m.width, 10, lipgloss.Center, lipgloss.Center, menuBox)

	help := HelpStyle.Width(m.width).Render("Use ↑/↓ to navigate, Enter to select, q to quit")

	controls := HelpStyle.Width(m.width).Render("\nPlayer 1: WASD    Player 2: Arrow keys")

	return title + "\n" + subtitle + "\n\n" + menuCentered + "\n" + help + controls
}

func (m Model) renderGame() string {
	state := m.getGameState()
	if state == nil {
		return "Loading..."
	}

	// Create game grid
	grid := make([][]rune, m.gameHeight)
	for y := range grid {
		grid[y] = make([]rune, m.gameWidth)
		for x := range grid[y] {
			grid[y][x] = ' '
		}
	}

	// Scale factors
	scaleX := float64(m.gameWidth) / state.ViewportWidth
	scaleY := float64(m.gameHeight) / state.ViewportHeight

	// Draw home bases
	for i, player := range state.Players {
		baseX := 0
		if i == 1 {
			baseX = m.gameWidth - 10
		}
		for y := m.gameHeight - 6; y < m.gameHeight; y++ {
			for x := baseX; x < baseX+10 && x < m.gameWidth; x++ {
				if y >= 0 && y < m.gameHeight && x >= 0 && x < m.gameWidth {
					grid[y][x] = '▓'
				}
			}
		}
		_ = player // Used above for base positioning
	}

	// Draw stars
	for _, star := range state.Stars {
		x := int(star.Position.X * scaleX)
		y := int(star.Position.Y * scaleY)
		if x >= 0 && x < m.gameWidth && y >= 0 && y < m.gameHeight {
			if star.IsSolid {
				grid[y][x] = '★'
			} else {
				grid[y][x] = '☆'
			}
		}
	}

	// Draw players
	for _, player := range state.Players {
		x := int(player.Position.X * scaleX)
		y := int(player.Position.Y * scaleY)
		if x >= 0 && x < m.gameWidth && y >= 0 && y < m.gameHeight {
			if player.ID == 1 {
				grid[y][x] = '●'
			} else {
				grid[y][x] = '■'
			}
		}
	}

	// Render grid with colors
	result := ""
	for y := range grid {
		for x := range grid[y] {
			ch := grid[y][x]
			switch ch {
			case '●':
				result += Player1Style.Render(string(ch))
			case '■':
				result += Player2Style.Render(string(ch))
			case '★':
				result += StarSolidStyle.Render(string(ch))
			case '☆':
				result += StarStyle.Render(string(ch))
			case '▓':
				result += HomeBaseStyle.Render(string(ch))
			default:
				result += string(ch)
			}
		}
		result += "\n"
	}

	// Info bar
	p1 := state.Players[0]
	p2 := state.Players[1]

	info := fmt.Sprintf(
		"%s Score: %d  Health: %s   │   %s Score: %d  Health: %s   │   Round: %d  Stars: %d/%d",
		Player1Style.Render("P1"),
		p1.Score,
		RenderHealthBar(p1.BaseHealth, 10),
		Player2Style.Render("P2"),
		p2.Score,
		RenderHealthBar(p2.BaseHealth, 10),
		state.Round,
		state.StarsCollected,
		state.StarsPerRound,
	)

	help := HelpStyle.Render("P1: WASD  P2: Arrows  q: Quit")

	return result + "\n" + InfoPanelStyle.Render(info) + "\n" + help
}

func (m Model) renderGameOver() string {
	state := m.getGameState()
	if state == nil {
		return "Loading..."
	}

	var winner string
	var winnerStyle lipgloss.Style

	if state.Winner == 0 {
		winner = "It's a Draw!"
		winnerStyle = TitleStyle
	} else if state.Winner == 1 {
		winner = "Player 1 Wins!"
		winnerStyle = Player1Style.Bold(true)
	} else {
		winner = "Player 2 Wins!"
		winnerStyle = Player2Style.Bold(true)
	}

	title := GameOverStyle.Width(m.width).Render("GAME OVER")
	winnerText := winnerStyle.Width(m.width).Align(lipgloss.Center).Render(winner)

	stats := fmt.Sprintf(
		"Final Scores:\n%s: %d points\n%s: %d points\n\nRound: %d",
		Player1Style.Render("Player 1"),
		state.Players[0].Score,
		Player2Style.Render("Player 2"),
		state.Players[1].Score,
		state.Round,
	)
	statsBox := MenuStyle.Render(stats)
	statsCentered := lipgloss.Place(m.width, 12, lipgloss.Center, lipgloss.Center, statsBox)

	help := HelpStyle.Width(m.width).Render("Press Enter to return to menu")

	return title + "\n\n" + winnerText + "\n\n" + statsCentered + "\n" + help
}

func (m Model) renderCelebration() string {
	state := m.getGameState()
	if state == nil {
		return "Loading..."
	}

	title := TitleStyle.Width(m.width).Render("✨ ROUND COMPLETE! ✨")

	roundInfo := fmt.Sprintf("Round %d Cleared!", state.Round)
	roundText := SubtitleStyle.Width(m.width).Render(roundInfo)

	stats := fmt.Sprintf(
		"Current Scores:\n%s: %d points\n%s: %d points",
		Player1Style.Render("Player 1"),
		state.Players[0].Score,
		Player2Style.Render("Player 2"),
		state.Players[1].Score,
	)
	statsBox := MenuStyle.Render(stats)
	statsCentered := lipgloss.Place(m.width, 10, lipgloss.Center, lipgloss.Center, statsBox)

	help := HelpStyle.Width(m.width).Render("Press Enter to start next round")

	return title + "\n\n" + roundText + "\n\n" + statsCentered + "\n" + help
}
