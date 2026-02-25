package physics

import (
	"math"
	"math/rand"
)

// CreateExplosion creates explosion particles at a position with default type
func (w *World) CreateExplosion(x, y float64, numParticles int) {
	w.CreateExplosionWithType(x, y, numParticles, ParticleTypeCollision)
}

// CreateExplosionWithType creates explosion particles with a specific type/color
func (w *World) CreateExplosionWithType(x, y float64, numParticles int, particleType ParticleType) {
	for i := 0; i < numParticles; i++ {
		// Random direction
		angle := rand.Float64() * 2 * math.Pi
		speed := rand.Float64()*150 + 50

		p := &Particle{
			X:       x,
			Y:       y,
			VX:      math.Cos(angle) * speed,
			VY:      math.Sin(angle)*speed - 50, // Bias upward initially
			Life:    rand.Float64()*1.5 + 0.5,   // 0.5 to 2 seconds
			MaxLife: 2.0,
			Size:    rand.Float64()*2 + 1,
			Type:    particleType,
		}
		w.Particles = append(w.Particles, p)
	}
}

// updateParticles updates all explosion particles
func (w *World) updateParticles(dt float64) {
	aliveParticles := make([]*Particle, 0)

	for _, p := range w.Particles {
		// Apply gravity
		p.VY += w.Gravity.Y * dt

		// Apply velocity
		p.X += p.VX * dt
		p.Y += p.VY * dt

		// Bounce off walls
		if p.X < 0 {
			p.X = 0
			p.VX = -p.VX * 0.6
		}
		if p.X > w.Width {
			p.X = w.Width
			p.VX = -p.VX * 0.6
		}

		// Bounce off floor
		if p.Y > w.Height {
			p.Y = w.Height
			p.VY = -p.VY * 0.5
			p.VX *= 0.8 // Friction
		}

		// Decrease life
		p.Life -= dt

		// Keep alive particles
		if p.Life > 0 {
			aliveParticles = append(aliveParticles, p)
		}
	}

	w.Particles = aliveParticles
}

// GetAllParticles returns all particles for rendering
func (w *World) GetAllParticles() []ParticleInfo {
	result := make([]ParticleInfo, len(w.Particles))

	for i, p := range w.Particles {
		result[i] = ParticleInfo{
			X:     p.X,
			Y:     p.Y,
			Size:  p.Size,
			Alpha: p.Life / p.MaxLife,
			Type:  p.Type,
		}
	}

	return result
}
