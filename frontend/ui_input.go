package frontend

import (
	"os/exec"
	"runtime"
	"strings"

	"github.com/common-nighthawk/go-figure"
	"github.com/gdamore/tcell/v2"
)

// openURL opens a URL in the default browser
func openURL(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default: // linux, freebsd, etc.
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

func (ui *TcellUI) handleKeyEvent(ev *tcell.EventKey) {
	switch ui.currentScreen {
	case UIScreenMenu:
		ui.handleMenuKeys(ev)
	case UIScreenPlaying:
		ui.handleGameKeys(ev)
	case UIScreenCelebration, UIScreenGameOver:
		ui.handleEndScreenKeys(ev)
	}

	// Global quit
	if ev.Key() == tcell.KeyCtrlC {
		ui.running = false
	}
}

func (ui *TcellUI) handleMenuKeys(ev *tcell.EventKey) {
	switch ev.Key() {
	case tcell.KeyUp:
		if ui.menuIndex > 0 {
			ui.menuIndex--
		}
	case tcell.KeyDown:
		if ui.menuIndex < len(ui.menuItems)-1 {
			ui.menuIndex++
		}
	case tcell.KeyEnter:
		switch ui.menuIndex {
		case 0: // Play vs Computer
			ui.gameMode = GameModeVsComputer
			ui.startGame()
		case 1: // Play vs Human
			ui.gameMode = GameModeVsHuman
			ui.startGame()
		case 2: // Quit
			ui.running = false
		}
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'q', 'Q':
			ui.running = false
		case 'k', 'K':
			// K opens Kartoza website
			openURL("https://kartoza.com")
		case 'd', 'D':
			// D opens donation/sponsor page
			openURL("https://github.com/sponsors/timlinux")
		case 'g', 'G':
			// G opens GitHub repository
			openURL("https://github.com/timlinux/little-boxes-go")
		case 'j', 'J':
			// Navigate down (vim-style)
			if ui.menuIndex < len(ui.menuItems)-1 {
				ui.menuIndex++
			}
		}
	}
}

func (ui *TcellUI) handleGameKeys(ev *tcell.EventKey) {
	// Player 1: WASD
	// Player 2: Arrow keys
	switch ev.Key() {
	case tcell.KeyUp:
		ui.physics.MovePlayer(2, 0, -1)
	case tcell.KeyDown:
		ui.physics.MovePlayer(2, 0, 1)
	case tcell.KeyLeft:
		ui.physics.MovePlayer(2, -1, 0)
	case tcell.KeyRight:
		ui.physics.MovePlayer(2, 1, 0)
	case tcell.KeyEscape:
		ui.currentScreen = UIScreenMenu
		ui.resetGame()
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'w', 'W':
			ui.physics.MovePlayer(1, 0, -1)
		case 's', 'S':
			ui.physics.MovePlayer(1, 0, 1)
		case 'a', 'A':
			ui.physics.MovePlayer(1, -1, 0)
		case 'd', 'D':
			ui.physics.MovePlayer(1, 1, 0)
		case 'q':
			ui.currentScreen = UIScreenMenu
			ui.resetGame()
		}
	}
}

func (ui *TcellUI) handleEndScreenKeys(ev *tcell.EventKey) {
	if ev.Key() == tcell.KeyEnter || (ev.Key() == tcell.KeyRune && ev.Rune() == ' ') {
		if ui.currentScreen == UIScreenCelebration {
			ui.startNextRound()
		} else {
			ui.currentScreen = UIScreenMenu
			ui.resetGame()
		}
	}
	if ev.Key() == tcell.KeyRune && ev.Rune() == 'q' {
		ui.currentScreen = UIScreenMenu
		ui.resetGame()
	}
}

func (ui *TcellUI) handleMouseEvent(ev *tcell.EventMouse) {
	buttons := ev.Buttons()

	// Track click state to prevent double-triggers
	isClicking := buttons&tcell.Button1 != 0
	if !isClicking {
		ui.lastClickHandled = false
		// Still process mouse movement for playing screen
		if ui.currentScreen == UIScreenPlaying {
			x, y := ev.Position()
			physX := float64(x-ui.gameAreaX) * 2
			physY := float64(y-ui.gameAreaY) * 4
			ui.physics.SetPlayerPosition(1, physX, physY)
		}
		return
	}

	// If we already handled this click, ignore
	if ui.lastClickHandled {
		// Still process mouse movement for playing screen
		if ui.currentScreen == UIScreenPlaying {
			x, y := ev.Position()
			physX := float64(x-ui.gameAreaX) * 2
			physY := float64(y-ui.gameAreaY) * 4
			ui.physics.SetPlayerPosition(1, physX, physY)
		}
		return
	}

	switch ui.currentScreen {
	case UIScreenMenu:
		// Left click to select menu item
		ui.lastClickHandled = true
		if buttons&tcell.Button1 != 0 {
			_, y := ev.Position()
			w, _ := ui.screen.Size()

			// Calculate menu box position (matching renderMenu)
			fig1 := figure.NewFigure("LITTLE", "small", true)
			fig2 := figure.NewFigure("BOXES", "small", true)
			lines1 := strings.Split(fig1.String(), "\n")
			lines2 := strings.Split(fig2.String(), "\n")
			titleEndY := 2 + len(lines1) + len(lines2)
			subY := titleEndY + 1
			boxY := subY + 3

			// Check menu items (each item is on boxY + 2 + i*2)
			for i := range ui.menuItems {
				itemY := boxY + 2 + i*2
				if y == itemY {
					switch i {
					case 0: // Play vs Computer
						ui.gameMode = GameModeVsComputer
						ui.startGame()
					case 1: // Play vs Human
						ui.gameMode = GameModeVsHuman
						ui.startGame()
					case 2: // Quit
						ui.running = false
					}
					break
				}
			}
			_ = w // suppress unused warning
		}

	case UIScreenPlaying:
		// Mouse movement controls Player 1 (clicking doesn't need debounce here)
		x, y := ev.Position()
		physX := float64(x-ui.gameAreaX) * 2
		physY := float64(y-ui.gameAreaY) * 4
		ui.physics.SetPlayerPosition(1, physX, physY)

	case UIScreenCelebration:
		// Left click to start next round
		ui.lastClickHandled = true
		ui.startNextRound()

	case UIScreenGameOver:
		// Left click to return to menu
		ui.lastClickHandled = true
		ui.currentScreen = UIScreenMenu
		ui.resetGame()
	}
}
