package physics

import "math"

// MovePlayer applies velocity to a player
func (w *World) MovePlayer(playerID int, dx, dy float64) {
	if playerID < 1 || playerID > 2 {
		return
	}
	idx := playerID - 1
	speed := 200.0

	w.Players[idx].Velocity.X = dx * speed
	w.Players[idx].Velocity.Y = dy * speed
}

// SetPlayerPosition directly sets a player's position
func (w *World) SetPlayerPosition(playerID int, x, y float64) {
	if playerID < 1 || playerID > 2 {
		return
	}
	idx := playerID - 1
	w.Players[idx].Position.X = x
	w.Players[idx].Position.Y = y
}

// GetPlayerPosition returns a player's current position
func (w *World) GetPlayerPosition(playerID int) (float64, float64) {
	if playerID < 1 || playerID > 2 {
		return 0, 0
	}
	idx := playerID - 1
	return w.Players[idx].Position.X, w.Players[idx].Position.Y
}

// GetPlayerRadius returns a player's radius
func (w *World) GetPlayerRadius(playerID int) float64 {
	if playerID < 1 || playerID > 2 {
		return 0
	}
	return w.Players[playerID-1].Radius
}

// IsPlayerOnHomeBase checks if a player is on their home base
func (w *World) IsPlayerOnHomeBase(playerID int) bool {
	if playerID < 1 || playerID > 2 {
		return false
	}
	idx := playerID - 1
	player := w.Players[idx]
	base := w.HomeBases[idx]

	return player.Position.X >= base.X &&
		player.Position.X <= base.X+base.Width &&
		player.Position.Y >= base.Y &&
		player.Position.Y <= base.Y+base.Height
}

// IsPlayerOnOpponentBase checks if a player is on the opponent's home base
func (w *World) IsPlayerOnOpponentBase(playerID int) bool {
	if playerID < 1 || playerID > 2 {
		return false
	}
	player := w.Players[playerID-1]
	// Opponent's base index is the opposite
	opponentIdx := 1 - (playerID - 1) // Player 1 -> opponent idx 1, Player 2 -> opponent idx 0
	base := w.HomeBases[opponentIdx]

	return player.Position.X >= base.X &&
		player.Position.X <= base.X+base.Width &&
		player.Position.Y >= base.Y &&
		player.Position.Y <= base.Y+base.Height
}

// GetDistanceFromHomeBase calculates distance from player to their home base center
func (w *World) GetDistanceFromHomeBase(playerID int) float64 {
	if playerID < 1 || playerID > 2 {
		return 0
	}
	idx := playerID - 1
	player := w.Players[idx]
	base := w.HomeBases[idx]

	baseCenterX := base.X + base.Width/2
	baseCenterY := base.Y + base.Height/2

	dx := player.Position.X - baseCenterX
	dy := player.Position.Y - baseCenterY

	return math.Sqrt(dx*dx + dy*dy)
}

// GetHomeBase returns the home base for a player
func (w *World) GetHomeBase(playerID int) *HomeBase {
	if playerID < 1 || playerID > 2 {
		return nil
	}
	return w.HomeBases[playerID-1]
}
