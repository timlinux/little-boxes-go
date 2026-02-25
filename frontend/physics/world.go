package physics

import (
	"math"
	"math/rand"

	"github.com/rudransh61/Physix-go/pkg/rigidbody"
	"github.com/rudransh61/Physix-go/pkg/vector"
	"github.com/timlinux/little-boxes/backend"
)

// NewWorld creates a new physics world
func NewWorld(width, height float64) *World {
	return &World{
		Width:      width,
		Height:     height,
		Gravity:    vector.Vector{X: 0, Y: 100}, // Gravity for particles
		Bodies:     make(map[string]*rigidbody.RigidBody),
		Players:    make([]*rigidbody.RigidBody, 2),
		HomeBases:  make([]*HomeBase, 2),
		StarBodies: make(map[string]*Star),
		Particles:  make([]*Particle, 0),
	}
}

// InitializePlayers sets up the player physics bodies
func (w *World) InitializePlayers(config backend.GameConfig) {
	// Scale home base size relative to viewport (use 15% of width, 20% of height)
	baseWidth := w.Width * 0.15
	baseHeight := w.Height * 0.20
	playerRadius := 6.0

	// Home bases (define first so players start inside them)
	w.HomeBases[0] = &HomeBase{
		X:        0,
		Y:        w.Height - baseHeight,
		Width:    baseWidth,
		Height:   baseHeight,
		PlayerID: 1,
	}

	w.HomeBases[1] = &HomeBase{
		X:        w.Width - baseWidth,
		Y:        w.Height - baseHeight,
		Width:    baseWidth,
		Height:   baseHeight,
		PlayerID: 2,
	}

	// Player 1 - center of left home base
	w.Players[0] = &rigidbody.RigidBody{
		Position: vector.Vector{
			X: w.HomeBases[0].X + baseWidth/2,
			Y: w.HomeBases[0].Y + baseHeight/2,
		},
		Velocity: vector.Vector{X: 0, Y: 0},
		Mass:     1.0,
		Shape:    "circle",
		Radius:   playerRadius,
	}

	// Player 2 - center of right home base
	w.Players[1] = &rigidbody.RigidBody{
		Position: vector.Vector{
			X: w.HomeBases[1].X + baseWidth/2,
			Y: w.HomeBases[1].Y + baseHeight/2,
		},
		Velocity: vector.Vector{X: 0, Y: 0},
		Mass:     1.0,
		Shape:    "circle",
		Radius:   playerRadius,
	}
}

// Update advances the physics simulation
func (w *World) Update(dt float64) {
	// Update players
	for _, player := range w.Players {
		if player == nil {
			continue
		}

		// Apply velocity
		player.Position.X += player.Velocity.X * dt
		player.Position.Y += player.Velocity.Y * dt

		// Apply friction/damping
		player.Velocity.X *= 0.9
		player.Velocity.Y *= 0.9

		// Clamp to bounds
		player.Position.X = math.Max(player.Radius, math.Min(w.Width-player.Radius, player.Position.X))
		player.Position.Y = math.Max(player.Radius, math.Min(w.Height-player.Radius, player.Position.Y))
	}

	// Update stars with pattern-based movement
	for _, star := range w.StarBodies {
		star.Age += dt
		star.Phase += dt

		// Check if star should become solid (after 5 seconds)
		if star.Age > 5 && !star.IsSolid {
			star.IsSolid = true
		}

		// Apply gravity
		star.Body.Velocity.Y += w.Gravity.Y * dt * 0.5 // Gentler gravity for stars

		// Apply pattern-specific movement
		switch star.Pattern {
		case backend.PatternSineWave:
			// Oscillate horizontally
			offset := math.Sin(star.Phase*3) * 50 * dt
			star.Body.Position.X += offset

		case backend.PatternErratic:
			// Random velocity changes
			if rand.Float64() < 0.1 {
				star.Body.Velocity.X += (rand.Float64() - 0.5) * 100
				star.Body.Velocity.Y += (rand.Float64() - 0.5) * 50
			}

		case backend.PatternZigzag:
			// Periodic direction reversals
			if int(star.Phase*2)%2 == 0 {
				star.Body.Position.X += 50 * dt
			} else {
				star.Body.Position.X -= 50 * dt
			}
		}

		// Apply velocity
		star.Body.Position.X += star.Body.Velocity.X * dt
		star.Body.Position.Y += star.Body.Velocity.Y * dt

		// Bounce off walls
		if star.Body.Position.X < star.Body.Radius {
			star.Body.Position.X = star.Body.Radius
			star.Body.Velocity.X = -star.Body.Velocity.X * 0.8
			// Change pattern on bounce
			star.Pattern = backend.MovementPattern(rand.Intn(3))
		}
		if star.Body.Position.X > w.Width-star.Body.Radius {
			star.Body.Position.X = w.Width - star.Body.Radius
			star.Body.Velocity.X = -star.Body.Velocity.X * 0.8
			star.Pattern = backend.MovementPattern(rand.Intn(3))
		}

		// Clamp vertical position (don't bounce off bottom, that's where explosion happens)
		if star.Body.Position.Y < star.Body.Radius {
			star.Body.Position.Y = star.Body.Radius
			star.Body.Velocity.Y = -star.Body.Velocity.Y * 0.5
		}
	}

	// Update particles with gravity
	w.updateParticles(dt)

	// Check particle-star collisions for star division
	w.checkParticleStarCollisions()
}

// Reset clears all dynamic bodies
func (w *World) Reset() {
	w.StarBodies = make(map[string]*Star)
	w.Particles = make([]*Particle, 0)
}

// GetWidth returns the world width
func (w *World) GetWidth() float64 {
	return w.Width
}

// GetHeight returns the world height
func (w *World) GetHeight() float64 {
	return w.Height
}
