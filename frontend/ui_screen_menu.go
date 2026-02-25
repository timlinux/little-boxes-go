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

	// Draw menu selection indicators using braille
	menuY := boxesY + 24
	menuItemHeight := 12

	for i := range ui.menuItems {
		itemY := menuY + i*menuItemHeight

		if i == ui.menuIndex {
			// Draw selection box/highlight
			boxLeft := subW/2 - 30
			boxRight := subW/2 + 30
			canvas.DrawRectOutline(boxLeft, itemY-2, boxRight, itemY+10)

			// Draw arrow indicators
			// Left arrow
			canvas.DrawLine(boxLeft-8, itemY+4, boxLeft-2, itemY+4)
			canvas.DrawLine(boxLeft-2, itemY+4, boxLeft-5, itemY+1)
			canvas.DrawLine(boxLeft-2, itemY+4, boxLeft-5, itemY+7)

			// Right arrow
			canvas.DrawLine(boxRight+2, itemY+4, boxRight+8, itemY+4)
			canvas.DrawLine(boxRight+2, itemY+4, boxRight+5, itemY+1)
			canvas.DrawLine(boxRight+2, itemY+4, boxRight+5, itemY+7)
		} else {
			// Draw small circle for unselected items
			canvas.DrawCircleOutline(subW/2, itemY+4, 4)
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
			} else if subY >= menuY-4 && subY < menuY+menuItemHeight*3+8 {
				// Menu area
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
	menuTextY := h/2 + 2
	for i, item := range ui.menuItems {
		y := menuTextY + i*2
		if i == ui.menuIndex {
			itemText := "> " + item + " <"
			ui.drawString(w/2-len(itemText)/2, y, itemText, styleMenuSel)
		} else {
			ui.drawString(w/2-len(item)/2, y, item, styleMenu)
		}
	}

	// Controls at bottom
	controls := "Arrow Keys: Navigate  |  Enter: Select  |  Q: Quit"
	ui.drawString(w/2-len(controls)/2, h-1, controls, styleInfo)
}
