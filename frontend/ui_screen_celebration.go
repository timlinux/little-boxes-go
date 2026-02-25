package frontend

import (
	"fmt"

	"github.com/gdamore/tcell/v2"
)

func (ui *TcellUI) renderCelebration() {
	w, h := ui.screen.Size()

	// Create a temporary canvas for the celebration screen
	canvas := NewBrailleCanvas(w, h)

	// Calculate subcell dimensions
	subW := canvas.GetSubWidth()
	subH := canvas.GetSubHeight()

	// Draw decorative border
	canvas.DrawRectOutline(2, 2, subW-3, subH-3)

	// Calculate positions for scores (in subcell coordinates)
	// Player 1 score on the left quarter
	p1ScoreX := subW/4 - GetBitmapNumberWidth(ui.player1Score)/2
	// Player 2 score on the right three-quarters
	p2ScoreX := subW*3/4 - GetBitmapNumberWidth(ui.player2Score)/2
	scoreY := subH / 3

	// Determine winner
	p1Winning := ui.player1Score > ui.player2Score
	p2Winning := ui.player2Score > ui.player1Score

	// Draw winner/loser indicators above scores
	indicatorY := scoreY - 16

	if p1Winning {
		// Draw crown/trophy for P1 winner
		drawCrown(canvas, subW/4, indicatorY)
	} else if p2Winning {
		// Draw X for P1 loser
		drawLoserX(canvas, subW/4, indicatorY)
	}

	if p2Winning {
		// Draw crown/trophy for P2 winner
		drawCrown(canvas, subW*3/4, indicatorY)
	} else if p1Winning {
		// Draw X for P2 loser
		drawLoserX(canvas, subW*3/4, indicatorY)
	}

	// Draw the big chunky score numbers
	canvas.DrawBitmapNumber(ui.player1Score, p1ScoreX, scoreY)
	canvas.DrawBitmapNumber(ui.player2Score, p2ScoreX, scoreY)

	// Draw energy bars as filled rectangles
	energyBarWidth := subW / 6
	energyBarHeight := 6
	energyY := scoreY + 20

	// Player 1 energy bar outline and fill
	p1EnergyX := subW/4 - energyBarWidth/2
	canvas.DrawRectOutline(p1EnergyX-1, energyY-1, p1EnergyX+energyBarWidth+1, energyY+energyBarHeight+1)
	p1FillWidth := int(float64(energyBarWidth) * ui.player1Energy)
	if p1FillWidth > 0 {
		canvas.DrawRect(p1EnergyX, energyY, p1EnergyX+p1FillWidth, energyY+energyBarHeight)
	}

	// Player 2 energy bar outline and fill
	p2EnergyX := subW*3/4 - energyBarWidth/2
	canvas.DrawRectOutline(p2EnergyX-1, energyY-1, p2EnergyX+energyBarWidth+1, energyY+energyBarHeight+1)
	p2FillWidth := int(float64(energyBarWidth) * ui.player2Energy)
	if p2FillWidth > 0 {
		canvas.DrawRect(p2EnergyX, energyY, p2EnergyX+p2FillWidth, energyY+energyBarHeight)
	}

	// Draw VS circle in the middle
	vsX := subW / 2
	vsY := scoreY + 6
	canvas.DrawCircleOutline(vsX, vsY, 8)

	// Render the canvas to the screen with colors
	for cellY := 0; cellY < h; cellY++ {
		for cellX := 0; cellX < w; cellX++ {
			char := canvas.GetChar(cellX, cellY)

			// Determine color based on position
			subX := cellX * 2
			style := styleDefault

			// Player 1 area (left side)
			if subX < subW/2 {
				// Check if in score area
				if cellY >= scoreY/4 && cellY < (scoreY+16)/4 {
					style = stylePlayer1
				} else if cellY >= energyY/4 && cellY < (energyY+energyBarHeight+4)/4 {
					// Energy bar area - color based on energy level
					if ui.player1Energy < 0.3 {
						style = styleEnergyLow
					} else if ui.player1Energy < 0.6 {
						style = styleEnergyMid
					} else {
						style = styleEnergyFull
					}
				} else {
					style = stylePlayer1
				}
			} else {
				// Player 2 area (right side)
				if cellY >= scoreY/4 && cellY < (scoreY+16)/4 {
					style = stylePlayer2
				} else if cellY >= energyY/4 && cellY < (energyY+energyBarHeight+4)/4 {
					// Energy bar area - color based on energy level
					if ui.player2Energy < 0.3 {
						style = styleEnergyLow
					} else if ui.player2Energy < 0.6 {
						style = styleEnergyMid
					} else {
						style = styleEnergyFull
					}
				} else {
					style = stylePlayer2
				}
			}

			// VS area in middle
			if subX >= subW/2-10 && subX <= subW/2+10 {
				style = styleWinner
			}

			if char != 0x2800 {
				ui.screen.SetContent(cellX, cellY, char, nil, style)
			}
		}
	}

	// Only use text for the header (as per requirements)
	header := fmt.Sprintf("ROUND %d COMPLETE!", ui.round)
	ui.drawString(w/2-len(header)/2, 0, header, styleTitle)

	// Player labels
	ui.drawString(w/4-4, 1, "PLAYER 1", stylePlayer1)
	ui.drawString(w*3/4-4, 1, "PLAYER 2", stylePlayer2)

	// Instructions at bottom
	instruction := "Press ENTER to continue  |  Q to quit"
	ui.drawString(w/2-len(instruction)/2, h-1, instruction, styleInfo)
}

// drawCrown draws a crown/trophy shape for the winner
func drawCrown(canvas *BrailleCanvas, cx, cy int) {
	// Crown shape - 3 points at top
	// Draw the base
	canvas.DrawRect(cx-8, cy+8, cx+8, cy+10)

	// Draw the three points
	canvas.DrawLine(cx-8, cy+8, cx-6, cy)   // Left point
	canvas.DrawLine(cx-6, cy, cx-4, cy+4)   // Left inner
	canvas.DrawLine(cx-4, cy+4, cx, cy-2)   // Middle point up
	canvas.DrawLine(cx, cy-2, cx+4, cy+4)   // Middle point down
	canvas.DrawLine(cx+4, cy+4, cx+6, cy)   // Right inner
	canvas.DrawLine(cx+6, cy, cx+8, cy+8)   // Right point

	// Fill the crown body
	for y := cy + 4; y <= cy+8; y++ {
		canvas.DrawLine(cx-7, y, cx+7, y)
	}

	// Draw jewels (small circles) on the points
	canvas.DrawCircle(cx-6, cy+1, 1)
	canvas.DrawCircle(cx, cy-1, 1)
	canvas.DrawCircle(cx+6, cy+1, 1)
}

// drawLoserX draws an X shape for the loser
func drawLoserX(canvas *BrailleCanvas, cx, cy int) {
	// Draw X with thick lines
	size := 6
	for i := -1; i <= 1; i++ {
		canvas.DrawLine(cx-size+i, cy-size, cx+size+i, cy+size)
		canvas.DrawLine(cx+size+i, cy-size, cx-size+i, cy+size)
	}
}

func (ui *TcellUI) drawScoreCard(x, y, width, height int, title string, score int, energy float64, playerStyle tcell.Style) {
	// Draw box
	ui.screen.SetContent(x, y, '╭', nil, playerStyle)
	ui.screen.SetContent(x+width-1, y, '╮', nil, playerStyle)
	ui.screen.SetContent(x, y+height-1, '╰', nil, playerStyle)
	ui.screen.SetContent(x+width-1, y+height-1, '╯', nil, playerStyle)
	for i := x + 1; i < x+width-1; i++ {
		ui.screen.SetContent(i, y, '─', nil, playerStyle)
		ui.screen.SetContent(i, y+height-1, '─', nil, playerStyle)
	}
	for i := y + 1; i < y+height-1; i++ {
		ui.screen.SetContent(x, i, '│', nil, playerStyle)
		ui.screen.SetContent(x+width-1, i, '│', nil, playerStyle)
	}

	// Title
	titleX := x + width/2 - len(title)/2
	ui.drawString(titleX, y+1, title, playerStyle)

	// Score
	scoreText := fmt.Sprintf("Score: %d pts", score)
	ui.drawString(x+3, y+3, scoreText, styleDefault)

	// Energy bar
	energyLabel := "Energy:"
	ui.drawString(x+3, y+4, energyLabel, styleDefault)
	barWidth := width - 14
	ui.drawEnergyBarInline(x+11, y+4, barWidth, energy)

	// Energy percentage
	energyPct := fmt.Sprintf("%d%%", int(energy*100))
	ui.drawString(x+width-6, y+4, energyPct, styleDefault)
}

func (ui *TcellUI) drawEnergyBarInline(x, y, width int, energy float64) {
	filled := int(energy * float64(width))
	barStyle := styleEnergyFull
	if energy < 0.6 {
		barStyle = styleEnergyMid
	}
	if energy < 0.3 {
		barStyle = styleEnergyLow
	}
	for i := 0; i < width; i++ {
		if i < filled {
			ui.screen.SetContent(x+i, y, '█', nil, barStyle)
		} else {
			ui.screen.SetContent(x+i, y, '░', nil, styleInfo)
		}
	}
}
