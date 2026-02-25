package frontend

import "github.com/gdamore/tcell/v2"

// Tcell Styles - Warm orange/gold color palette
var (
	styleDefault     = tcell.StyleDefault
	stylePlayer1     = tcell.StyleDefault.Foreground(tcell.ColorLime).Bold(true)
	stylePlayer2     = tcell.StyleDefault.Foreground(tcell.ColorOrangeRed).Bold(true)
	styleStar        = tcell.StyleDefault.Foreground(tcell.ColorYellow).Bold(true)
	styleStarSolid   = tcell.StyleDefault.Foreground(tcell.ColorGold).Bold(true)
	styleHomeBase1        = tcell.StyleDefault.Foreground(tcell.ColorLime)      // Match player 1 color
	styleHomeBase2        = tcell.StyleDefault.Foreground(tcell.ColorOrangeRed) // Match player 2 color
	styleHomeBaseEmpty    = tcell.StyleDefault.Foreground(tcell.ColorRed)       // Base undefended (player away)
	styleTitle       = tcell.StyleDefault.Foreground(tcell.ColorGold).Bold(true)
	styleTitleGlow   = tcell.StyleDefault.Foreground(tcell.ColorOrange).Bold(true)
	styleMenu        = tcell.StyleDefault.Foreground(tcell.ColorWhite)
	styleMenuSel     = tcell.StyleDefault.Foreground(tcell.ColorGold).Bold(true)
	styleMenuBox     = tcell.StyleDefault.Foreground(tcell.ColorOrange)
	styleEnergyFull  = tcell.StyleDefault.Foreground(tcell.ColorLime)
	styleEnergyMid   = tcell.StyleDefault.Foreground(tcell.ColorYellow)
	styleEnergyLow   = tcell.StyleDefault.Foreground(tcell.ColorRed)
	styleInfo        = tcell.StyleDefault.Foreground(tcell.ColorSilver)
	styleBorder      = tcell.StyleDefault.Foreground(tcell.ColorOrange)
	styleGameArea         = tcell.StyleDefault.Foreground(tcell.ColorWhite)
	styleParticle         = tcell.StyleDefault.Foreground(tcell.ColorWhite).Bold(true)         // Collision sparks - white
	styleParticleStar     = tcell.StyleDefault.Foreground(tcell.ColorLightYellow).Bold(true)   // Non-solid star debris - light yellow
	styleParticleStarSolid = tcell.StyleDefault.Foreground(tcell.ColorLightGoldenrodYellow).Bold(true) // Solid star debris - light gold
	styleCelebrate   = tcell.StyleDefault.Foreground(tcell.ColorGold).Bold(true)
	styleStarDeco    = tcell.StyleDefault.Foreground(tcell.ColorGold)
	styleWinner      = tcell.StyleDefault.Foreground(tcell.ColorGold).Bold(true)
	styleButton      = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorGold).Bold(true)
	styleButtonHover = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorOrange).Bold(true)
)
