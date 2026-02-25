package frontend

import (
	"fmt"
	"math"

	"github.com/gdamore/tcell/v2"
	"github.com/timlinux/little-boxes/frontend/physics"
)

func (ui *TcellUI) render() {
	switch ui.currentScreen {
	case UIScreenMenu:
		ui.screen.Clear()
		ui.renderMenu()
		ui.screen.Show()
	case UIScreenPlaying:
		// Use optimized rendering for gameplay (no full clear)
		ui.renderGameOptimized()
	case UIScreenCelebration:
		ui.screen.Clear()
		ui.renderCelebration()
		ui.screen.Show()
	case UIScreenGameOver:
		ui.screen.Clear()
		ui.renderGameOver()
		ui.screen.Show()
	}
}

func (ui *TcellUI) renderGame() {
	// Clear braille canvas (back buffer)
	ui.canvas.Clear()

	// Draw home bases on braille canvas
	ui.renderHomeBases()

	// Draw stars on braille canvas
	ui.renderStars()

	// Draw explosion particles on braille canvas
	ui.renderParticles()

	// Draw players on braille canvas
	ui.renderPlayers()

	// Render braille canvas to screen
	ui.renderBrailleCanvas()

	// Draw HUD (not using braille, using regular text)
	ui.renderHUD()

	// Draw border around game area
	ui.drawGameBorder()
}

// renderGameOptimized uses double buffering for smooth, flicker-free rendering
func (ui *TcellUI) renderGameOptimized() {
	// Clear the back buffer
	ui.canvas.Clear()

	// Draw all game elements to the back buffer
	ui.renderHomeBases()
	ui.renderStars()
	ui.renderParticles()
	ui.renderPlayers()

	// Swap buffers and get dirty regions
	ui.canvas.SwapBuffers()

	// Render only changed braille cells to screen with colors
	ui.renderBrailleCanvasOptimized()

	// HUD elements need to be redrawn each frame (they change frequently)
	ui.renderHUD()

	// Border only needs to be drawn once, but it's cheap
	ui.drawGameBorder()

	// Show the updated screen
	ui.screen.Show()
}

// renderBrailleCanvasOptimized renders the braille canvas using cached characters
func (ui *TcellUI) renderBrailleCanvasOptimized() {
	// Get positions for coloring
	stars := ui.physics.GetAllStars()
	particles := ui.physics.GetAllParticles()
	p1x, p1y := ui.physics.GetPlayerPosition(1)
	p2x, p2y := ui.physics.GetPlayerPosition(2)
	base1 := ui.physics.GetHomeBase(1)
	base2 := ui.physics.GetHomeBase(2)
	p1OnBase := ui.physics.IsPlayerOnHomeBase(1)
	p2OnBase := ui.physics.IsPlayerOnHomeBase(2)

	for cellY := 0; cellY < ui.canvas.GetHeight(); cellY++ {
		for cellX := 0; cellX < ui.canvas.GetWidth(); cellX++ {
			// Get the cached character (computed during SwapBuffers)
			char := ui.canvas.GetCachedChar(cellX, cellY)

			screenX := ui.gameAreaX + cellX
			screenY := ui.gameAreaY + cellY

			if char == 0x2800 {
				// Empty cell - clear it
				ui.screen.SetContent(screenX, screenY, ' ', nil, styleGameArea)
				continue
			}

			// Determine color based on what's in this cell
			subX := float64(cellX*2 + 1)
			subY := float64(cellY*4 + 2)

			style := styleGameArea

			// Check if home base (lowest priority)
			// Base turns red if player is away (undefended)
			if base1 != nil && subX >= base1.X && subX <= base1.X+base1.Width &&
				subY >= base1.Y && subY <= base1.Y+base1.Height {
				if p1OnBase {
					style = styleHomeBase1
				} else {
					style = styleHomeBaseEmpty
				}
			}
			if base2 != nil && subX >= base2.X && subX <= base2.X+base2.Width &&
				subY >= base2.Y && subY <= base2.Y+base2.Height {
				if p2OnBase {
					style = styleHomeBase2
				} else {
					style = styleHomeBaseEmpty
				}
			}

			// Check if a star is in this cell
			for _, star := range stars {
				if math.Abs(star.X-subX) < 10 && math.Abs(star.Y-subY) < 10 {
					if star.IsSolid {
						style = styleStarSolid
					} else {
						style = styleStar
					}
					break
				}
			}

			// Check if a particle is in this cell (higher priority than stars)
			for _, p := range particles {
				if math.Abs(p.X-subX) < 4 && math.Abs(p.Y-subY) < 8 {
					switch p.Type {
					case physics.ParticleTypeStar:
						style = styleParticleStar
					case physics.ParticleTypeStarSolid:
						style = styleParticleStarSolid
					default:
						style = styleParticle
					}
					break
				}
			}

			// Check if player 1 is in this cell (highest priority)
			// When on base, player appears as negative space (not colored)
			if math.Abs(p1x-subX) < 8 && math.Abs(p1y-subY) < 8 {
				if !p1OnBase {
					style = stylePlayer1
				}
				// When on base, keep the base color (player is negative space)
			}

			// Check if player 2 is in this cell (highest priority)
			// When on base, player appears as negative space (not colored)
			if math.Abs(p2x-subX) < 8 && math.Abs(p2y-subY) < 8 {
				if !p2OnBase {
					style = stylePlayer2
				}
				// When on base, keep the base color (player is negative space)
			}

			ui.screen.SetContent(screenX, screenY, char, nil, style)
		}
	}
}

func (ui *TcellUI) renderHomeBases() {
	// Home base 1 (bottom left) - filled rectangle
	base1 := ui.physics.GetHomeBase(1)
	if base1 != nil {
		x1 := int(base1.X)
		y1 := int(base1.Y)
		x2 := int(base1.X + base1.Width)
		y2 := int(base1.Y + base1.Height)
		ui.canvas.DrawRect(x1, y1, x2, y2)
	}

	// Home base 2 (bottom right) - filled rectangle
	base2 := ui.physics.GetHomeBase(2)
	if base2 != nil {
		x1 := int(base2.X)
		y1 := int(base2.Y)
		x2 := int(base2.X + base2.Width)
		y2 := int(base2.Y + base2.Height)
		ui.canvas.DrawRect(x1, y1, x2, y2)
	}
}

func (ui *TcellUI) renderStars() {
	stars := ui.physics.GetAllStars()
	for _, star := range stars {
		x := int(star.X)
		y := int(star.Y)
		radius := int(8 * star.Scale) // Base radius scaled

		if star.IsSolid {
			// Filled star
			ui.canvas.DrawFilledStar(x, y, radius, radius/2)
		} else {
			// Outline star
			ui.canvas.DrawStar(x, y, radius, radius/2)
		}
	}
}

func (ui *TcellUI) renderPlayers() {
	// Player 1
	p1x, p1y := ui.physics.GetPlayerPosition(1)
	radius1 := 6
	if ui.physics.IsPlayerOnHomeBase(1) {
		// Clear a circle (negative space) when on base - appears as black orb
		ui.canvas.ClearCircle(int(p1x), int(p1y), radius1)
	} else {
		// Circle when off base
		ui.canvas.DrawCircle(int(p1x), int(p1y), radius1)
	}

	// Player 2
	p2x, p2y := ui.physics.GetPlayerPosition(2)
	radius2 := 6
	if ui.physics.IsPlayerOnHomeBase(2) {
		// Clear a circle (negative space) when on base - appears as black orb
		ui.canvas.ClearCircle(int(p2x), int(p2y), radius2)
	} else {
		// Circle when off base
		ui.canvas.DrawCircle(int(p2x), int(p2y), radius2)
	}
}

func (ui *TcellUI) renderParticles() {
	particles := ui.physics.GetAllParticles()
	for _, p := range particles {
		// Draw particle as a small circle based on its size
		x := int(p.X)
		y := int(p.Y)
		size := int(p.Size)
		if size < 1 {
			size = 1
		}
		// Draw filled circle for particle
		ui.canvas.DrawCircle(x, y, size)
	}
}

func (ui *TcellUI) renderBrailleCanvas() {
	// Render braille canvas to terminal
	// We need to render different elements with different colors
	// So we'll render the canvas multiple times with masks

	// First, get all star positions for coloring
	stars := ui.physics.GetAllStars()
	particles := ui.physics.GetAllParticles()
	p1x, p1y := ui.physics.GetPlayerPosition(1)
	p2x, p2y := ui.physics.GetPlayerPosition(2)
	p1OnBase := ui.physics.IsPlayerOnHomeBase(1)
	p2OnBase := ui.physics.IsPlayerOnHomeBase(2)

	for cellY := 0; cellY < ui.canvas.GetHeight(); cellY++ {
		for cellX := 0; cellX < ui.canvas.GetWidth(); cellX++ {
			char := ui.canvas.GetChar(cellX, cellY)
			if char == 0x2800 { // Empty braille
				continue
			}

			// Determine color based on what's in this cell
			screenX := ui.gameAreaX + cellX
			screenY := ui.gameAreaY + cellY

			// Convert cell to subcell center
			subX := float64(cellX*2 + 1)
			subY := float64(cellY*4 + 2)

			style := styleGameArea

			// Check if home base (lowest priority)
			// Base turns red if player is away (undefended)
			base1 := ui.physics.GetHomeBase(1)
			base2 := ui.physics.GetHomeBase(2)
			if base1 != nil && subX >= base1.X && subX <= base1.X+base1.Width &&
				subY >= base1.Y && subY <= base1.Y+base1.Height {
				if p1OnBase {
					style = styleHomeBase1
				} else {
					style = styleHomeBaseEmpty
				}
			}
			if base2 != nil && subX >= base2.X && subX <= base2.X+base2.Width &&
				subY >= base2.Y && subY <= base2.Y+base2.Height {
				if p2OnBase {
					style = styleHomeBase2
				} else {
					style = styleHomeBaseEmpty
				}
			}

			// Check if a star is in this cell
			for _, star := range stars {
				if math.Abs(star.X-subX) < 10 && math.Abs(star.Y-subY) < 10 {
					if star.IsSolid {
						style = styleStarSolid
					} else {
						style = styleStar
					}
					break
				}
			}

			// Check if a particle is in this cell (higher priority than stars)
			for _, p := range particles {
				if math.Abs(p.X-subX) < 4 && math.Abs(p.Y-subY) < 8 {
					switch p.Type {
					case physics.ParticleTypeStar:
						style = styleParticleStar
					case physics.ParticleTypeStarSolid:
						style = styleParticleStarSolid
					default:
						style = styleParticle
					}
					break
				}
			}

			// Check if player 1 is in this cell (highest priority)
			// When on base, player appears as negative space (not colored)
			if math.Abs(p1x-subX) < 8 && math.Abs(p1y-subY) < 8 {
				if !p1OnBase {
					style = stylePlayer1
				}
				// When on base, keep the base color (player is negative space)
			}

			// Check if player 2 is in this cell (highest priority)
			// When on base, player appears as negative space (not colored)
			if math.Abs(p2x-subX) < 8 && math.Abs(p2y-subY) < 8 {
				if !p2OnBase {
					style = stylePlayer2
				}
				// When on base, keep the base color (player is negative space)
			}

			ui.screen.SetContent(screenX, screenY, char, nil, style)
		}
	}
}

func (ui *TcellUI) drawGameBorder() {
	x1 := ui.gameAreaX - 1
	y1 := ui.gameAreaY - 1
	x2 := ui.gameAreaX + ui.gameAreaWidth
	y2 := ui.gameAreaY + ui.gameAreaHeight

	// Corners
	ui.screen.SetContent(x1, y1, '╭', nil, styleBorder)
	ui.screen.SetContent(x2, y1, '╮', nil, styleBorder)
	ui.screen.SetContent(x1, y2, '╰', nil, styleBorder)
	ui.screen.SetContent(x2, y2, '╯', nil, styleBorder)

	// Horizontal lines
	for x := x1 + 1; x < x2; x++ {
		ui.screen.SetContent(x, y1, '─', nil, styleBorder)
		ui.screen.SetContent(x, y2, '─', nil, styleBorder)
	}

	// Vertical lines
	for y := y1 + 1; y < y2; y++ {
		ui.screen.SetContent(x1, y, '│', nil, styleBorder)
		ui.screen.SetContent(x2, y, '│', nil, styleBorder)
	}
}

func (ui *TcellUI) renderHUD() {
	w, _ := ui.screen.Size()

	// Top bar - Player stats with energy bars
	// Player 1 (left)
	ui.drawString(2, 0, "P1:", stylePlayer1)
	ui.drawString(6, 0, fmt.Sprintf("%3d", ui.player1Score), styleDefault)
	ui.drawString(10, 0, "Energy:", styleInfo)
	ui.drawEnergyBar(18, 0, 12, ui.player1Energy, stylePlayer1)

	// Round info (center)
	roundInfo := fmt.Sprintf("Round %d | Stars: %d/%d", ui.round, ui.starsCollected, ui.starsPerRound)
	ui.drawString(w/2-len(roundInfo)/2, 0, roundInfo, styleTitle)

	// Player 2 (right)
	ui.drawEnergyBar(w-32, 0, 12, ui.player2Energy, stylePlayer2)
	ui.drawString(w-18, 0, "Energy:", styleInfo)
	ui.drawString(w-10, 0, fmt.Sprintf("%3d", ui.player2Score), styleDefault)
	ui.drawString(w-5, 0, ":P2", stylePlayer2)

	// Bottom help
	_, h := ui.screen.Size()
	var help string
	if ui.gameMode == GameModeVsComputer {
		help = "P1: WASD/Mouse | P2: AI | ESC: Menu | Collect stars OFF base to replenish energy!"
	} else {
		help = "P1: WASD/Mouse | P2: Arrows | ESC: Menu | Collect stars OFF base to replenish energy!"
	}
	ui.drawString(w/2-len(help)/2, h-1, help, styleInfo)
}

func (ui *TcellUI) drawEnergyBar(x, y, width int, energy float64, playerStyle tcell.Style) {
	filled := int(energy * float64(width))

	// Determine bar color based on energy level
	barStyle := styleEnergyFull
	if energy < 0.6 {
		barStyle = styleEnergyMid
	}
	if energy < 0.3 {
		barStyle = styleEnergyLow
	}

	// Draw bar using block characters
	for i := 0; i < width; i++ {
		if i < filled {
			ui.screen.SetContent(x+i, y, '█', nil, barStyle)
		} else {
			ui.screen.SetContent(x+i, y, '░', nil, styleInfo)
		}
	}
}

// Helper function for drawing strings
func (ui *TcellUI) drawString(x, y int, s string, style tcell.Style) {
	for i, r := range s {
		ui.screen.SetContent(x+i, y, r, nil, style)
	}
}
