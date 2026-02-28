package frontend

func (ui *TcellUI) renderMenu() {
	w, h := ui.screen.Size()

	// Create a temporary canvas for the menu screen
	canvas := NewBrailleCanvas(w, h)

	// Calculate subcell dimensions
	subW := canvas.GetSubWidth()
	subH := canvas.GetSubHeight()

	// Draw decorative border
	canvas.DrawRectOutline(2, 2, subW-3, subH-3)

	// Draw "LITTLE" title
	littleWidth := GetBitmapTextWidth("LITTLE")
	littleX := subW/2 - littleWidth/2
	littleY := 8
	canvas.DrawBitmapText("LITTLE", littleX, littleY)

	// Draw "BOXES" below
	boxesWidth := GetBitmapTextWidth("BOXES")
	boxesX := subW/2 - boxesWidth/2
	boxesY := littleY + 16
	canvas.DrawBitmapText("BOXES", boxesX, boxesY)

	// Draw decorative stars around the title
	starPositions := []struct{ x, y int }{
		{littleX - 15, littleY + 6},
		{littleX + littleWidth + 10, littleY + 6},
		{boxesX - 15, boxesY + 6},
		{boxesX + boxesWidth + 10, boxesY + 6},
	}
	for _, pos := range starPositions {
		canvas.DrawStar(pos.x, pos.y, 6, 3)
	}

	// Calculate menu text position first (this is the source of truth)
	menuTextY := h/2 + 2
	menuItemSpacing := 2 // cells between menu items

	// Convert text cell positions to subcell coordinates for braille selection box
	// Each terminal cell is 2 subcells wide and 4 subcells tall
	for i := range ui.menuItems {
		textCellY := menuTextY + i*menuItemSpacing
		// Convert cell Y to subcell Y (multiply by 4 for braille subcells)
		itemSubY := textCellY * 4

		if i == ui.menuIndex {
			// Draw selection box/highlight around the text position
			boxLeft := subW/2 - 50
			boxRight := subW/2 + 50
			canvas.DrawRectOutline(boxLeft, itemSubY-2, boxRight, itemSubY+6)

			// Draw arrow indicators
			// Left arrow
			canvas.DrawLine(boxLeft-8, itemSubY+2, boxLeft-2, itemSubY+2)
			canvas.DrawLine(boxLeft-2, itemSubY+2, boxLeft-5, itemSubY-1)
			canvas.DrawLine(boxLeft-2, itemSubY+2, boxLeft-5, itemSubY+5)

			// Right arrow
			canvas.DrawLine(boxRight+2, itemSubY+2, boxRight+8, itemSubY+2)
			canvas.DrawLine(boxRight+2, itemSubY+2, boxRight+5, itemSubY-1)
			canvas.DrawLine(boxRight+2, itemSubY+2, boxRight+5, itemSubY+5)
		} else {
			// Draw small circle for unselected items
			canvas.DrawCircleOutline(subW/2, itemSubY+2, 4)
		}
	}

	// Render the canvas to the screen with colors
	for cellY := 0; cellY < h; cellY++ {
		for cellX := 0; cellX < w; cellX++ {
			char := canvas.GetChar(cellX, cellY)

			subY := cellY * 4
			style := styleDefault

			// Title area - gold color
			if subY >= littleY-4 && subY < boxesY+16 {
				style = styleTitle
			} else if cellY >= menuTextY-1 && cellY <= menuTextY+len(ui.menuItems)*menuItemSpacing {
				// Menu area - use cell coordinates for text alignment
				style = styleMenuSel
			} else {
				style = styleBorder
			}

			if char != 0x2800 {
				ui.screen.SetContent(cellX, cellY, char, nil, style)
			}
		}
	}

	// Only text for header and menu items (per requirements)
	header := "LITTLE BOXES"
	ui.drawString(w/2-len(header)/2, 0, header, styleTitle)

	// Menu items as text (since they need to be readable)
	for i, item := range ui.menuItems {
		y := menuTextY + i*menuItemSpacing
		if i == ui.menuIndex {
			itemText := "> " + item + " <"
			ui.drawString(w/2-len(itemText)/2, y, itemText, styleMenuSel)
		} else {
			ui.drawString(w/2-len(item)/2, y, item, styleMenu)
		}
	}

	// Controls at bottom
	controls := "Arrow Keys: Navigate  |  Enter: Select  |  Q: Quit"
	ui.drawString(w/2-len(controls)/2, h-3, controls, styleInfo)

	// Branding footer with keyboard shortcuts
	branding := "Made with <3 by [K]artoza | [D]onate! | [G]itHub"
	ui.drawString(w/2-len(branding)/2, h-1, branding, styleInfo)
}
