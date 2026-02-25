package physics

import "math"

// CheckStarCollision checks if a player collides with a star
func (w *World) CheckStarCollision(playerID int) string {
	return w.CheckStarPlayerCollisionPrecise(playerID)
}

// CheckStarPlayerCollisionPrecise checks for precise subpixel collision between star and player
// Returns star ID if collision detected, empty string otherwise
func (w *World) CheckStarPlayerCollisionPrecise(playerID int) string {
	if playerID < 1 || playerID > 2 {
		return ""
	}
	idx := playerID - 1
	player := w.Players[idx]

	px := player.Position.X
	py := player.Position.Y
	pr := player.Radius

	for id, star := range w.StarBodies {
		sx := star.Body.Position.X
		sy := star.Body.Position.Y
		sr := star.Body.Radius

		// Check if circles overlap using precise distance calculation
		dx := px - sx
		dy := py - sy
		distSq := dx*dx + dy*dy
		radiusSum := pr + sr

		if distSq < radiusSum*radiusSum {
			// Circles overlap - now check for exact subpixel overlap
			// Sample points around both circles
			if w.checkSubpixelOverlap(px, py, pr, sx, sy, sr) {
				return id
			}
		}
	}

	return ""
}

// checkSubpixelOverlap checks if any subpixel of circle1 overlaps with circle2
func (w *World) checkSubpixelOverlap(x1, y1, r1, x2, y2, r2 float64) bool {
	// Sample points around the edge of circle1 (the player)
	numSamples := 16
	for i := 0; i < numSamples; i++ {
		angle := float64(i) * 2 * math.Pi / float64(numSamples)

		// Point on player circle edge
		testX := x1 + r1*math.Cos(angle)
		testY := y1 + r1*math.Sin(angle)

		// Check if this point is inside the star circle
		dx := testX - x2
		dy := testY - y2
		if dx*dx+dy*dy < r2*r2 {
			return true
		}
	}

	// Also check center of player against star
	dx := x1 - x2
	dy := y1 - y2
	if dx*dx+dy*dy < r2*r2 {
		return true
	}

	// Check center of star against player
	if dx*dx+dy*dy < r1*r1 {
		return true
	}

	return false
}

// CheckPlayerCollision checks if the two players are colliding
// Returns true if colliding, along with the collision point coordinates
func (w *World) CheckPlayerCollision() (bool, float64, float64) {
	if w.Players[0] == nil || w.Players[1] == nil {
		return false, 0, 0
	}

	p1 := w.Players[0]
	p2 := w.Players[1]

	dx := p2.Position.X - p1.Position.X
	dy := p2.Position.Y - p1.Position.Y
	distSq := dx*dx + dy*dy
	radiusSum := p1.Radius + p2.Radius

	if distSq < radiusSum*radiusSum {
		// Collision detected - return midpoint as collision point
		midX := (p1.Position.X + p2.Position.X) / 2
		midY := (p1.Position.Y + p2.Position.Y) / 2
		return true, midX, midY
	}

	return false, 0, 0
}

// RepelPlayers pushes the two players apart from each other
func (w *World) RepelPlayers(repelForce float64) {
	if w.Players[0] == nil || w.Players[1] == nil {
		return
	}

	p1 := w.Players[0]
	p2 := w.Players[1]

	dx := p2.Position.X - p1.Position.X
	dy := p2.Position.Y - p1.Position.Y
	dist := math.Sqrt(dx*dx + dy*dy)

	if dist < 0.1 {
		// Players are on top of each other, push in random direction
		dist = 0.1
		dx = 1
		dy = 0
	}

	// Normalize direction
	nx := dx / dist
	ny := dy / dist

	// Apply repulsion velocity to both players (opposite directions)
	p1.Velocity.X = -nx * repelForce
	p1.Velocity.Y = -ny * repelForce
	p2.Velocity.X = nx * repelForce
	p2.Velocity.Y = ny * repelForce

	// Also separate them slightly to prevent repeated collisions
	separation := (p1.Radius + p2.Radius - dist) / 2
	if separation > 0 {
		p1.Position.X -= nx * separation
		p1.Position.Y -= ny * separation
		p2.Position.X += nx * separation
		p2.Position.Y += ny * separation
	}
}

// checkParticleStarCollisions checks if particles hit stars and divides them
func (w *World) checkParticleStarCollisions() {
	starsToDivide := make([]string, 0)

	for _, p := range w.Particles {
		for id, star := range w.StarBodies {
			// Check if particle is inside star
			dx := p.X - star.Body.Position.X
			dy := p.Y - star.Body.Position.Y
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < star.Body.Radius+p.Size {
				// Only divide if star is big enough
				if star.Body.Radius > 3 {
					starsToDivide = append(starsToDivide, id)
				}
				break
			}
		}
	}

	// Divide stars
	for _, id := range starsToDivide {
		w.divideStar(id)
	}
}
