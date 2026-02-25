package frontend

import (
	"github.com/charmbracelet/lipgloss"
)

// Color constants
var (
	ColorPlayer1      = lipgloss.Color("10")  // Green
	ColorPlayer2      = lipgloss.Color("9")   // Red
	ColorStar         = lipgloss.Color("11")  // Yellow
	ColorStarSolid    = lipgloss.Color("220") // Gold
	ColorHomeBase     = lipgloss.Color("8")   // Gray
	ColorBackground   = lipgloss.Color("0")   // Black
	ColorText         = lipgloss.Color("15")  // White
	ColorTextDim      = lipgloss.Color("8")   // Gray
	ColorHealthFull   = lipgloss.Color("10")  // Green
	ColorHealthMid    = lipgloss.Color("11")  // Yellow
	ColorHealthLow    = lipgloss.Color("9")   // Red
	ColorTitle        = lipgloss.Color("14")  // Cyan
	ColorHighlight    = lipgloss.Color("13")  // Magenta
)

// Styles
var (
	// Title style
	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorTitle).
			Bold(true).
			Align(lipgloss.Center)

	// Subtitle style
	SubtitleStyle = lipgloss.NewStyle().
			Foreground(ColorTextDim).
			Align(lipgloss.Center)

	// Player 1 style
	Player1Style = lipgloss.NewStyle().
			Foreground(ColorPlayer1).
			Bold(true)

	// Player 2 style
	Player2Style = lipgloss.NewStyle().
			Foreground(ColorPlayer2).
			Bold(true)

	// Star style
	StarStyle = lipgloss.NewStyle().
			Foreground(ColorStar).
			Bold(true)

	// Solid star style
	StarSolidStyle = lipgloss.NewStyle().
			Foreground(ColorStarSolid).
			Bold(true)

	// Home base style
	HomeBaseStyle = lipgloss.NewStyle().
			Foreground(ColorHomeBase).
			Background(lipgloss.Color("236"))

	// Score style
	ScoreStyle = lipgloss.NewStyle().
			Foreground(ColorText).
			Bold(true)

	// Health bar styles
	HealthFullStyle = lipgloss.NewStyle().
			Foreground(ColorHealthFull)

	HealthMidStyle = lipgloss.NewStyle().
			Foreground(ColorHealthMid)

	HealthLowStyle = lipgloss.NewStyle().
			Foreground(ColorHealthLow)

	// Menu style
	MenuStyle = lipgloss.NewStyle().
			Foreground(ColorText).
			Padding(1, 2).
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorTitle)

	// Selected menu item
	MenuSelectedStyle = lipgloss.NewStyle().
				Foreground(ColorHighlight).
				Bold(true)

	// Game over style
	GameOverStyle = lipgloss.NewStyle().
			Foreground(ColorTitle).
			Bold(true).
			Align(lipgloss.Center).
			Padding(2)

	// Info panel style
	InfoPanelStyle = lipgloss.NewStyle().
			Foreground(ColorTextDim).
			Padding(0, 1)

	// Help style
	HelpStyle = lipgloss.NewStyle().
			Foreground(ColorTextDim).
			Align(lipgloss.Center)
)

// Characters for rendering
const (
	PlayerChar      = "█"
	StarOutlineChar = "☆"
	StarSolidChar   = "★"
	HomeBaseChar    = "▓"
	EmptyChar       = " "
	HealthFullChar  = "█"
	HealthEmptyChar = "░"
	BorderHChar     = "─"
	BorderVChar     = "│"
	BorderTLChar    = "╭"
	BorderTRChar    = "╯"
	BorderBLChar    = "╰"
	BorderBRChar    = "╯"
)

// RenderHealthBar renders a health bar with the given percentage
func RenderHealthBar(health float64, width int) string {
	filled := int(health * float64(width))
	empty := width - filled

	var style lipgloss.Style
	if health > 0.6 {
		style = HealthFullStyle
	} else if health > 0.3 {
		style = HealthMidStyle
	} else {
		style = HealthLowStyle
	}

	bar := ""
	for i := 0; i < filled; i++ {
		bar += style.Render(HealthFullChar)
	}
	for i := 0; i < empty; i++ {
		bar += HealthEmptyChar
	}

	return bar
}

// GetHealthColor returns the appropriate color based on health level
func GetHealthColor(health float64) lipgloss.Color {
	if health > 0.6 {
		return ColorHealthFull
	} else if health > 0.3 {
		return ColorHealthMid
	}
	return ColorHealthLow
}
