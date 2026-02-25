package frontend

import (
	"fmt"
)

func (ui *TcellUI) renderGameOver() {
	w, h := ui.screen.Size()

	// Create a temporary canvas for the game over screen
	canvas := NewBrailleCanvas(w, h)

	// Calculate subcell dimensions
	subW := canvas.GetSubWidth()
	subH := canvas.GetSubHeight()

	// Draw decorative border
	canvas.DrawRectOutline(2, 2, subW-3, subH-3)

	// Draw a large skull or game over symbol in the center top
	drawGameOverSymbol(canvas, subW/2, 20)

	// Calculate positions for final scores
	p1ScoreX := subW/4 - GetBitmapNumberWidth(ui.player1Score)/2
	p2ScoreX := subW*3/4 - GetBitmapNumberWidth(ui.player2Score)/2
	scoreY := subH/2 - 6

	// Determine winner and draw indicators
	p1Won := ui.winner == 1
	p2Won := ui.winner == 2
	indicatorY := scoreY - 16

	if p1Won {
		drawCrown(canvas, subW/4, indicatorY)
		drawLoserX(canvas, subW*3/4, indicatorY)
	} else if p2Won {
		drawLoserX(canvas, subW/4, indicatorY)
		drawCrown(canvas, subW*3/4, indicatorY)
	}
	// If draw (winner == 0), no indicators

	// Draw the final scores
	canvas.DrawBitmapNumber(ui.player1Score, p1ScoreX, scoreY)
	canvas.DrawBitmapNumber(ui.player2Score, p2ScoreX, scoreY)

	// Draw round counter as bitmap number in center
	roundY := scoreY + 20
	roundNumX := subW/2 - GetBitmapNumberWidth(ui.round)/2
	canvas.DrawBitmapNumber(ui.round, roundNumX, roundY)

	// Draw a circle around the round number
	canvas.DrawCircleOutline(subW/2, roundY+6, 12)

	// Render the canvas to the screen with colors
	for cellY := 0; cellY < h; cellY++ {
		for cellX := 0; cellX < w; cellX++ {
			char := canvas.GetChar(cellX, cellY)

			// Determine color based on position
			subX := cellX * 2
			style := styleDefault

			// Player 1 area (left side)
			if subX < subW/2-15 {
				if p1Won {
					style = stylePlayer1
				} else if p2Won {
					style = styleEnergyLow // Red for loser
				} else {
					style = stylePlayer1
				}
			} else if subX > subW/2+15 {
				// Player 2 area (right side)
				if p2Won {
					style = stylePlayer2
				} else if p1Won {
					style = styleEnergyLow // Red for loser
				} else {
					style = stylePlayer2
				}
			} else {
				// Center area
				style = styleWinner
			}

			if char != 0x2800 {
				ui.screen.SetContent(cellX, cellY, char, nil, style)
			}
		}
	}

	// Only use text for the header
	header := "GAME OVER"
	ui.drawString(w/2-len(header)/2, 0, header, styleTitle)

	// Winner announcement
	var winnerText string
	switch ui.winner {
	case 0:
		winnerText = "IT'S A DRAW!"
	case 1:
		winnerText = "PLAYER 1 WINS!"
	case 2:
		winnerText = "PLAYER 2 WINS!"
	}
	ui.drawString(w/2-len(winnerText)/2, 1, winnerText, styleWinner)

	// Player labels
	ui.drawString(w/4-4, 2, "PLAYER 1", stylePlayer1)
	ui.drawString(w*3/4-4, 2, "PLAYER 2", stylePlayer2)

	// Round label in center
	roundLabel := fmt.Sprintf("ROUNDS: %d", ui.round)
	ui.drawString(w/2-len(roundLabel)/2, h-4, roundLabel, styleInfo)

	// Instructions at bottom
	instruction := "Press ENTER to return to menu  |  Q to quit"
	ui.drawString(w/2-len(instruction)/2, h-1, instruction, styleInfo)
}

// drawGameOverSymbol draws a skull-like symbol for game over
func drawGameOverSymbol(canvas *BrailleCanvas, cx, cy int) {
	// Draw a simple skull shape
	// Head outline
	canvas.DrawCircleOutline(cx, cy, 12)

	// Eyes (two smaller circles)
	canvas.DrawCircle(cx-5, cy-2, 3)
	canvas.DrawCircle(cx+5, cy-2, 3)

	// Nose (small triangle/line)
	canvas.DrawLine(cx, cy+2, cx-2, cy+5)
	canvas.DrawLine(cx, cy+2, cx+2, cy+5)

	// Mouth (horizontal line with vertical teeth lines)
	canvas.DrawLine(cx-6, cy+8, cx+6, cy+8)
	for i := -4; i <= 4; i += 2 {
		canvas.DrawLine(cx+i, cy+8, cx+i, cy+11)
	}
}
