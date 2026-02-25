package physics

import (
	"math"
	"math/rand"

	"github.com/google/uuid"
	"github.com/rudransh61/Physix-go/pkg/rigidbody"
	"github.com/rudransh61/Physix-go/pkg/vector"
	"github.com/timlinux/little-boxes/backend"
)

// AddStar adds a star to the physics world
func (w *World) AddStar(id string, x, y float64, pattern backend.MovementPattern) {
	w.AddStarWithRadius(id, x, y, pattern, 10.0)
}

// AddStarWithRadius adds a star with a specific radius
func (w *World) AddStarWithRadius(id string, x, y float64, pattern backend.MovementPattern, radius float64) {
	// Random velocity with downward bias
	vx := (rand.Float64() - 0.5) * 100
	vy := rand.Float64()*30 + 20 // Always moving down initially

	body := &rigidbody.RigidBody{
		Position: vector.Vector{X: x, Y: y},
		Velocity: vector.Vector{X: vx, Y: vy},
		Mass:     0.5,
		Shape:    "circle",
		Radius:   radius,
	}

	w.StarBodies[id] = &Star{
		Body:       body,
		Pattern:    pattern,
		Phase:      0,
		Age:        0,
		IsSolid:    false,
		BaseRadius: radius,
	}
}

// RemoveStar removes a star from the physics world
func (w *World) RemoveStar(id string) {
	delete(w.StarBodies, id)
}

// GetExpiredStars returns IDs of stars that have exceeded their lifetime
func (w *World) GetExpiredStars() []string {
	var expired []string
	for id, star := range w.StarBodies {
		if star.Age > 10 {
			expired = append(expired, id)
		}
	}
	return expired
}

// GetStarPosition returns a star's position and state
func (w *World) GetStarPosition(id string) (x, y float64, isSolid bool, exists bool) {
	star, ok := w.StarBodies[id]
	if !ok {
		return 0, 0, false, false
	}
	return star.Body.Position.X, star.Body.Position.Y, star.IsSolid, true
}

// GetStarRadius returns a star's radius
func (w *World) GetStarRadius(id string) float64 {
	star, ok := w.StarBodies[id]
	if !ok {
		return 0
	}
	return star.Body.Radius
}

// GetAllStars returns all star IDs and their positions
func (w *World) GetAllStars() map[string]StarInfo {
	result := make(map[string]StarInfo)

	for id, star := range w.StarBodies {
		// Pulsing scale based on phase
		scale := 1.0 + 0.3*math.Sin(star.Phase*4)
		result[id] = StarInfo{
			X:       star.Body.Position.X,
			Y:       star.Body.Position.Y,
			IsSolid: star.IsSolid,
			Scale:   scale,
			Radius:  star.Body.Radius,
		}
	}

	return result
}

// divideStar splits a star into two smaller stars
func (w *World) divideStar(id string) {
	star, ok := w.StarBodies[id]
	if !ok {
		return
	}

	// Get original position and velocity
	x := star.Body.Position.X
	y := star.Body.Position.Y
	vx := star.Body.Velocity.X
	vy := star.Body.Velocity.Y
	newRadius := star.Body.Radius / 2

	// Remove original star
	delete(w.StarBodies, id)

	// Only create new stars if they're big enough
	if newRadius < 2 {
		return
	}

	// Create two new stars going in opposite directions
	id1 := uuid.New().String()[:8]
	id2 := uuid.New().String()[:8]

	// Star 1 - goes left-ish
	w.StarBodies[id1] = &Star{
		Body: &rigidbody.RigidBody{
			Position: vector.Vector{X: x - newRadius, Y: y},
			Velocity: vector.Vector{X: vx - 50, Y: vy - 30},
			Mass:     0.25,
			Shape:    "circle",
			Radius:   newRadius,
		},
		Pattern:    backend.MovementPattern(rand.Intn(3)),
		Phase:      0,
		Age:        star.Age,
		IsSolid:    star.IsSolid,
		BaseRadius: newRadius,
	}

	// Star 2 - goes right-ish
	w.StarBodies[id2] = &Star{
		Body: &rigidbody.RigidBody{
			Position: vector.Vector{X: x + newRadius, Y: y},
			Velocity: vector.Vector{X: vx + 50, Y: vy - 30},
			Mass:     0.25,
			Shape:    "circle",
			Radius:   newRadius,
		},
		Pattern:    backend.MovementPattern(rand.Intn(3)),
		Phase:      0,
		Age:        star.Age,
		IsSolid:    star.IsSolid,
		BaseRadius: newRadius,
	}
}
