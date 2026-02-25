package frontend

// Braille subcell rendering
// Each terminal character cell can represent a 2x4 grid of dots using braille characters
// This gives us 2x horizontal and 4x vertical resolution for smooth graphics
//
// Braille dot positions:
// ┌───┬───┐
// │ 1 │ 4 │
// ├───┼───┤
// │ 2 │ 5 │
// ├───┼───┤
// │ 3 │ 6 │
// ├───┼───┤
// │ 7 │ 8 │
// └───┴───┘
//
// Unicode braille starts at U+2800 (empty) and each dot adds a bit:
// dot 1 = 0x01, dot 2 = 0x02, dot 3 = 0x04, dot 4 = 0x08
// dot 5 = 0x10, dot 6 = 0x20, dot 7 = 0x40, dot 8 = 0x80

const (
	brailleBase = 0x2800
)

// BrailleCanvas provides subcell rendering using braille characters
// Uses double buffering for smooth, flicker-free rendering
type BrailleCanvas struct {
	width      int        // Width in terminal cells
	height     int        // Height in terminal cells
	subWidth   int        // Width in subcells (width * 2)
	subHeight  int        // Height in subcells (height * 4)
	frontBuffer [][]bool  // Currently displayed buffer
	backBuffer  [][]bool  // Buffer being drawn to
	pixels     [][]bool   // Alias to current back buffer for compatibility
	charCache  [][]rune   // Cache of computed braille characters
	dirtyFlags [][]bool   // Track which cells need updating
}

// NewBrailleCanvas creates a new braille canvas with double buffering
func NewBrailleCanvas(width, height int) *BrailleCanvas {
	subWidth := width * 2
	subHeight := height * 4

	frontBuffer := make([][]bool, subHeight)
	backBuffer := make([][]bool, subHeight)
	for y := 0; y < subHeight; y++ {
		frontBuffer[y] = make([]bool, subWidth)
		backBuffer[y] = make([]bool, subWidth)
	}

	charCache := make([][]rune, height)
	dirtyFlags := make([][]bool, height)
	for y := 0; y < height; y++ {
		charCache[y] = make([]rune, width)
		dirtyFlags[y] = make([]bool, width)
		for x := 0; x < width; x++ {
			charCache[y][x] = brailleBase // Empty braille
			dirtyFlags[y][x] = true       // Initially all dirty
		}
	}

	return &BrailleCanvas{
		width:       width,
		height:      height,
		subWidth:    subWidth,
		subHeight:   subHeight,
		frontBuffer: frontBuffer,
		backBuffer:  backBuffer,
		pixels:      backBuffer, // Draw to back buffer
		charCache:   charCache,
		dirtyFlags:  dirtyFlags,
	}
}

// Clear clears the back buffer for drawing
func (bc *BrailleCanvas) Clear() {
	for y := range bc.backBuffer {
		for x := range bc.backBuffer[y] {
			bc.backBuffer[y][x] = false
		}
	}
}

// SwapBuffers swaps front and back buffers, computing dirty regions
// Returns true if any cells changed
func (bc *BrailleCanvas) SwapBuffers() bool {
	anyDirty := false

	// Compare buffers and mark dirty cells
	for cellY := 0; cellY < bc.height; cellY++ {
		for cellX := 0; cellX < bc.width; cellX++ {
			// Check if any subcell in this cell changed
			subX := cellX * 2
			subY := cellY * 4
			changed := false

			for dy := 0; dy < 4 && !changed; dy++ {
				for dx := 0; dx < 2 && !changed; dx++ {
					y := subY + dy
					x := subX + dx
					if y < bc.subHeight && x < bc.subWidth {
						if bc.backBuffer[y][x] != bc.frontBuffer[y][x] {
							changed = true
						}
					}
				}
			}

			if changed {
				bc.dirtyFlags[cellY][cellX] = true
				anyDirty = true

				// Compute and cache the new character
				bc.charCache[cellY][cellX] = bc.computeChar(cellX, cellY)
			}
		}
	}

	// Swap buffers
	bc.frontBuffer, bc.backBuffer = bc.backBuffer, bc.frontBuffer
	bc.pixels = bc.backBuffer

	return anyDirty
}

// IsDirty returns whether a cell needs to be redrawn
func (bc *BrailleCanvas) IsDirty(cellX, cellY int) bool {
	if cellX < 0 || cellX >= bc.width || cellY < 0 || cellY >= bc.height {
		return false
	}
	return bc.dirtyFlags[cellY][cellX]
}

// ClearDirty clears the dirty flag for a cell after it's been drawn
func (bc *BrailleCanvas) ClearDirty(cellX, cellY int) {
	if cellX >= 0 && cellX < bc.width && cellY >= 0 && cellY < bc.height {
		bc.dirtyFlags[cellY][cellX] = false
	}
}

// GetCachedChar returns the cached braille character (faster than GetChar)
func (bc *BrailleCanvas) GetCachedChar(cellX, cellY int) rune {
	if cellX < 0 || cellX >= bc.width || cellY < 0 || cellY >= bc.height {
		return ' '
	}
	return bc.charCache[cellY][cellX]
}

// computeChar computes the braille character for a cell from the front buffer
func (bc *BrailleCanvas) computeChar(cellX, cellY int) rune {
	subX := cellX * 2
	subY := cellY * 4

	var code rune = brailleBase

	// Use backBuffer since we just drew to it
	if subY < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY][subX] {
		code |= 0x01
	}
	if subY+1 < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY+1][subX] {
		code |= 0x02
	}
	if subY+2 < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY+2][subX] {
		code |= 0x04
	}
	if subY < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY][subX+1] {
		code |= 0x08
	}
	if subY+1 < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY+1][subX+1] {
		code |= 0x10
	}
	if subY+2 < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY+2][subX+1] {
		code |= 0x20
	}
	if subY+3 < bc.subHeight && subX < bc.subWidth && bc.backBuffer[subY+3][subX] {
		code |= 0x40
	}
	if subY+3 < bc.subHeight && subX+1 < bc.subWidth && bc.backBuffer[subY+3][subX+1] {
		code |= 0x80
	}

	return code
}

// SetPixel sets a subcell pixel
func (bc *BrailleCanvas) SetPixel(x, y int) {
	if x >= 0 && x < bc.subWidth && y >= 0 && y < bc.subHeight {
		bc.pixels[y][x] = true
	}
}

// ClearPixel clears a subcell pixel
func (bc *BrailleCanvas) ClearPixel(x, y int) {
	if x >= 0 && x < bc.subWidth && y >= 0 && y < bc.subHeight {
		bc.pixels[y][x] = false
	}
}

// GetPixel returns the state of a subcell pixel
func (bc *BrailleCanvas) GetPixel(x, y int) bool {
	if x >= 0 && x < bc.subWidth && y >= 0 && y < bc.subHeight {
		return bc.pixels[y][x]
	}
	return false
}

// DrawLine draws a line using Bresenham's algorithm
func (bc *BrailleCanvas) DrawLine(x1, y1, x2, y2 int) {
	dx := abs(x2 - x1)
	dy := abs(y2 - y1)
	sx := 1
	sy := 1
	if x1 > x2 {
		sx = -1
	}
	if y1 > y2 {
		sy = -1
	}
	err := dx - dy

	for {
		bc.SetPixel(x1, y1)
		if x1 == x2 && y1 == y2 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x1 += sx
		}
		if e2 < dx {
			err += dx
			y1 += sy
		}
	}
}

// DrawCircle draws a filled circle
func (bc *BrailleCanvas) DrawCircle(cx, cy, radius int) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				bc.SetPixel(cx+x, cy+y)
			}
		}
	}
}

// DrawCircleOutline draws a circle outline
func (bc *BrailleCanvas) DrawCircleOutline(cx, cy, radius int) {
	x := radius
	y := 0
	err := 0

	for x >= y {
		bc.SetPixel(cx+x, cy+y)
		bc.SetPixel(cx+y, cy+x)
		bc.SetPixel(cx-y, cy+x)
		bc.SetPixel(cx-x, cy+y)
		bc.SetPixel(cx-x, cy-y)
		bc.SetPixel(cx-y, cy-x)
		bc.SetPixel(cx+y, cy-x)
		bc.SetPixel(cx+x, cy-y)

		y++
		if err <= 0 {
			err += 2*y + 1
		}
		if err > 0 {
			x--
			err -= 2*x + 1
		}
	}
}

// DrawRect draws a filled rectangle
func (bc *BrailleCanvas) DrawRect(x1, y1, x2, y2 int) {
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			bc.SetPixel(x, y)
		}
	}
}

// ClearRect clears a filled rectangle (negative space)
func (bc *BrailleCanvas) ClearRect(x1, y1, x2, y2 int) {
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			bc.ClearPixel(x, y)
		}
	}
}

// ClearCircle clears a filled circle (negative space)
func (bc *BrailleCanvas) ClearCircle(cx, cy, radius int) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				bc.ClearPixel(cx+x, cy+y)
			}
		}
	}
}

// DrawRectOutline draws a rectangle outline
func (bc *BrailleCanvas) DrawRectOutline(x1, y1, x2, y2 int) {
	bc.DrawLine(x1, y1, x2, y1) // Top
	bc.DrawLine(x1, y2, x2, y2) // Bottom
	bc.DrawLine(x1, y1, x1, y2) // Left
	bc.DrawLine(x2, y1, x2, y2) // Right
}

// DrawStar draws a 5-pointed star
func (bc *BrailleCanvas) DrawStar(cx, cy, outerRadius, innerRadius int) {
	// 5 points, alternating between outer and inner radius
	// Starting from top (270 degrees)
	import_math_used := false
	_ = import_math_used

	for angle := 0; angle < 360; angle++ {
		// Determine if this angle is near a point
		pointAngle := (angle + 270) % 360 // Start from top
		nearPoint := pointAngle % 72      // 360/5 = 72 degrees per point

		var radius int
		if nearPoint < 36 {
			// Interpolate from outer to inner
			t := float64(nearPoint) / 36.0
			radius = int(float64(outerRadius)*(1-t) + float64(innerRadius)*t)
		} else {
			// Interpolate from inner to outer
			t := float64(nearPoint-36) / 36.0
			radius = int(float64(innerRadius)*(1-t) + float64(outerRadius)*t)
		}

		// Convert to radians and calculate position
		rad := float64(angle) * 3.14159265 / 180.0
		x := cx + int(float64(radius)*sin(rad))
		y := cy - int(float64(radius)*cos(rad))
		bc.SetPixel(x, y)
	}
}

// DrawFilledStar draws a filled 5-pointed star
func (bc *BrailleCanvas) DrawFilledStar(cx, cy, outerRadius, innerRadius int) {
	// Fill by drawing lines from center to outline
	for angle := 0; angle < 360; angle += 2 {
		pointAngle := (angle + 270) % 360
		nearPoint := pointAngle % 72

		var radius int
		if nearPoint < 36 {
			t := float64(nearPoint) / 36.0
			radius = int(float64(outerRadius)*(1-t) + float64(innerRadius)*t)
		} else {
			t := float64(nearPoint-36) / 36.0
			radius = int(float64(innerRadius)*(1-t) + float64(outerRadius)*t)
		}

		rad := float64(angle) * 3.14159265 / 180.0
		x := cx + int(float64(radius)*sin(rad))
		y := cy - int(float64(radius)*cos(rad))
		bc.DrawLine(cx, cy, x, y)
	}
}

// GetChar returns the braille character for a terminal cell position
func (bc *BrailleCanvas) GetChar(cellX, cellY int) rune {
	if cellX < 0 || cellX >= bc.width || cellY < 0 || cellY >= bc.height {
		return ' '
	}

	// Calculate subcell positions
	subX := cellX * 2
	subY := cellY * 4

	// Build braille character from 8 dots
	var code rune = brailleBase

	// Dot positions in braille:
	// 1 4   -> bits 0, 3
	// 2 5   -> bits 1, 4
	// 3 6   -> bits 2, 5
	// 7 8   -> bits 6, 7

	if bc.GetPixel(subX, subY) {
		code |= 0x01 // dot 1
	}
	if bc.GetPixel(subX, subY+1) {
		code |= 0x02 // dot 2
	}
	if bc.GetPixel(subX, subY+2) {
		code |= 0x04 // dot 3
	}
	if bc.GetPixel(subX+1, subY) {
		code |= 0x08 // dot 4
	}
	if bc.GetPixel(subX+1, subY+1) {
		code |= 0x10 // dot 5
	}
	if bc.GetPixel(subX+1, subY+2) {
		code |= 0x20 // dot 6
	}
	if bc.GetPixel(subX, subY+3) {
		code |= 0x40 // dot 7
	}
	if bc.GetPixel(subX+1, subY+3) {
		code |= 0x80 // dot 8
	}

	return code
}

// GetWidth returns the width in terminal cells
func (bc *BrailleCanvas) GetWidth() int {
	return bc.width
}

// GetHeight returns the height in terminal cells
func (bc *BrailleCanvas) GetHeight() int {
	return bc.height
}

// GetSubWidth returns the width in subcells
func (bc *BrailleCanvas) GetSubWidth() int {
	return bc.subWidth
}

// GetSubHeight returns the height in subcells
func (bc *BrailleCanvas) GetSubHeight() int {
	return bc.subHeight
}

// ToTerminalX converts a physics X coordinate to subcell X
func (bc *BrailleCanvas) ToTerminalX(physicsX, physicsWidth float64) int {
	return int(physicsX / physicsWidth * float64(bc.subWidth))
}

// ToTerminalY converts a physics Y coordinate to subcell Y
func (bc *BrailleCanvas) ToTerminalY(physicsY, physicsHeight float64) int {
	return int(physicsY / physicsHeight * float64(bc.subHeight))
}

// Helper functions

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func sin(x float64) float64 {
	// Simple sine approximation using Taylor series
	// sin(x) ≈ x - x³/6 + x⁵/120 - x⁷/5040
	// Normalize x to [-π, π]
	for x > 3.14159265 {
		x -= 2 * 3.14159265
	}
	for x < -3.14159265 {
		x += 2 * 3.14159265
	}

	x2 := x * x
	x3 := x2 * x
	x5 := x3 * x2
	x7 := x5 * x2

	return x - x3/6 + x5/120 - x7/5040
}

func cos(x float64) float64 {
	return sin(x + 3.14159265/2)
}

// Bitmap font for big chunky numbers (each digit is 8 pixels wide x 12 pixels tall)
// 1 = pixel on, 0 = pixel off
var bitmapDigits = map[rune][]string{
	'0': {
		" XXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		" XXXX ",
	},
	'1': {
		"  XX  ",
		" XXX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"XXXXXX",
	},
	'2': {
		" XXXX ",
		"XX  XX",
		"    XX",
		"   XX ",
		"  XX  ",
		" XX   ",
		"XX    ",
		"XXXXXX",
	},
	'3': {
		" XXXX ",
		"XX  XX",
		"    XX",
		"  XXX ",
		"    XX",
		"    XX",
		"XX  XX",
		" XXXX ",
	},
	'4': {
		"   XXX",
		"  X XX",
		" X  XX",
		"X   XX",
		"XXXXXX",
		"    XX",
		"    XX",
		"    XX",
	},
	'5': {
		"XXXXXX",
		"XX    ",
		"XXXXX ",
		"    XX",
		"    XX",
		"    XX",
		"XX  XX",
		" XXXX ",
	},
	'6': {
		" XXXX ",
		"XX    ",
		"XX    ",
		"XXXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		" XXXX ",
	},
	'7': {
		"XXXXXX",
		"    XX",
		"   XX ",
		"  XX  ",
		"  XX  ",
		" XX   ",
		" XX   ",
		" XX   ",
	},
	'8': {
		" XXXX ",
		"XX  XX",
		"XX  XX",
		" XXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		" XXXX ",
	},
	'9': {
		" XXXX ",
		"XX  XX",
		"XX  XX",
		" XXXXX",
		"    XX",
		"    XX",
		"XX  XX",
		" XXXX ",
	},
}

// DrawBitmapDigit draws a single digit at the given position using the bitmap font
func (bc *BrailleCanvas) DrawBitmapDigit(digit rune, x, y int) int {
	bitmap, ok := bitmapDigits[digit]
	if !ok {
		return 0
	}

	for row, line := range bitmap {
		for col, char := range line {
			if char == 'X' {
				bc.SetPixel(x+col, y+row)
			}
		}
	}

	return 6 // Return width of digit (6 chars wide)
}

// DrawBitmapNumber draws a number as big chunky digits
func (bc *BrailleCanvas) DrawBitmapNumber(num int, x, y int) int {
	// Convert number to string
	numStr := ""
	if num == 0 {
		numStr = "0"
	} else {
		n := num
		for n > 0 {
			numStr = string(rune('0'+n%10)) + numStr
			n /= 10
		}
	}

	// Draw each digit
	totalWidth := 0
	for _, digit := range numStr {
		width := bc.DrawBitmapDigit(digit, x+totalWidth, y)
		totalWidth += width + 2 // 2 pixel gap between digits
	}

	return totalWidth
}

// GetBitmapNumberWidth returns the width of a number when rendered as bitmap
func GetBitmapNumberWidth(num int) int {
	// Convert number to string
	numStr := ""
	if num == 0 {
		numStr = "0"
	} else {
		n := num
		for n > 0 {
			numStr = string(rune('0'+n%10)) + numStr
			n /= 10
		}
	}

	// Each digit is 6 pixels wide with 2 pixel gap
	return len(numStr)*6 + (len(numStr)-1)*2
}

// Bitmap font for letters (each letter is 6 pixels wide x 8 pixels tall)
var bitmapLetters = map[rune][]string{
	'L': {
		"XX    ",
		"XX    ",
		"XX    ",
		"XX    ",
		"XX    ",
		"XX    ",
		"XX    ",
		"XXXXXX",
	},
	'I': {
		"XXXXXX",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"XXXXXX",
	},
	'T': {
		"XXXXXX",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
		"  XX  ",
	},
	'E': {
		"XXXXXX",
		"XX    ",
		"XX    ",
		"XXXXX ",
		"XX    ",
		"XX    ",
		"XX    ",
		"XXXXXX",
	},
	'B': {
		"XXXXX ",
		"XX  XX",
		"XX  XX",
		"XXXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XXXXX ",
	},
	'O': {
		" XXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		"XX  XX",
		" XXXX ",
	},
	'X': {
		"XX  XX",
		"XX  XX",
		" XXXX ",
		"  XX  ",
		" XXXX ",
		"XX  XX",
		"XX  XX",
		"XX  XX",
	},
	'S': {
		" XXXX ",
		"XX  XX",
		"XX    ",
		" XXX  ",
		"   XX ",
		"    XX",
		"XX  XX",
		" XXXX ",
	},
	' ': {
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
		"      ",
	},
}

// DrawBitmapLetter draws a single letter at the given position
func (bc *BrailleCanvas) DrawBitmapLetter(letter rune, x, y int) int {
	bitmap, ok := bitmapLetters[letter]
	if !ok {
		return 0
	}

	for row, line := range bitmap {
		for col, char := range line {
			if char == 'X' {
				bc.SetPixel(x+col, y+row)
			}
		}
	}

	return 6 // Return width of letter (6 chars wide)
}

// DrawBitmapText draws text using bitmap letters
func (bc *BrailleCanvas) DrawBitmapText(text string, x, y int) int {
	totalWidth := 0
	for _, letter := range text {
		width := bc.DrawBitmapLetter(letter, x+totalWidth, y)
		if width > 0 {
			totalWidth += width + 2 // 2 pixel gap between letters
		}
	}
	return totalWidth
}

// GetBitmapTextWidth returns the width of text when rendered as bitmap
func GetBitmapTextWidth(text string) int {
	count := 0
	for _, letter := range text {
		if _, ok := bitmapLetters[letter]; ok {
			count++
		}
	}
	if count == 0 {
		return 0
	}
	// Each letter is 6 pixels wide with 2 pixel gap
	return count*6 + (count-1)*2
}
