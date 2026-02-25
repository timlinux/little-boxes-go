package physics

import (
	"github.com/rudransh61/Physix-go/pkg/rigidbody"
	"github.com/rudransh61/Physix-go/pkg/vector"
	"github.com/timlinux/little-boxes/backend"
)

// ParticleType indicates the source/color of a particle
type ParticleType int

const (
	ParticleTypeStar       ParticleType = iota // Yellow - from non-solid star
	ParticleTypeStarSolid                      // Red/Orange - from solid star
	ParticleTypeCollision                      // White/Spark - from player collision
)

// Particle represents an explosion particle
type Particle struct {
	X, Y     float64
	VX, VY   float64
	Life     float64 // Remaining life in seconds
	MaxLife  float64
	Size     float64
	Type     ParticleType
}

// HomeBase represents a home base in physics space
type HomeBase struct {
	X, Y, Width, Height float64
	PlayerID            int
}

// Star wraps a star with its physics body
type Star struct {
	Body       *rigidbody.RigidBody
	Pattern    backend.MovementPattern
	Phase      float64
	Age        float64
	IsSolid    bool
	BaseRadius float64 // Original radius for division tracking
}

// World manages the physics simulation for the game
type World struct {
	Width      float64
	Height     float64
	Gravity    vector.Vector
	Bodies     map[string]*rigidbody.RigidBody
	Players    []*rigidbody.RigidBody
	HomeBases  []*HomeBase
	StarBodies map[string]*Star
	Particles  []*Particle
}

// StarInfo contains star rendering information
type StarInfo struct {
	X, Y    float64
	IsSolid bool
	Scale   float64
	Radius  float64
}

// ParticleInfo contains particle rendering information
type ParticleInfo struct {
	X, Y, Size float64
	Alpha      float64 // 0-1 based on remaining life
	Type       ParticleType
}
