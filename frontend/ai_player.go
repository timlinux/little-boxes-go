package frontend

import (
	"math"
	"math/rand"

	bt "github.com/joeycumines/go-behaviortree"
	"github.com/timlinux/little-boxes/frontend/physics"
)

// AIPlayer represents a computer-controlled player
type AIPlayer struct {
	playerID      int
	physics       *physics.World
	energy        *float64
	difficulty    float64 // 0.0 = easy, 1.0 = hard
	targetStarID  string
	decisionTimer float64
	behaviorTree  bt.Node
	restTimer     float64 // How long we've been resting on base
	maxRestTime   float64 // Maximum time to rest before going back out
}

// NewAIPlayer creates a new AI-controlled player
func NewAIPlayer(playerID int, pw *physics.World, energy *float64, difficulty float64) *AIPlayer {
	ai := &AIPlayer{
		playerID:      playerID,
		physics:       pw,
		energy:        energy,
		difficulty:    difficulty,
		decisionTimer: 0,
		restTimer:     0,
		maxRestTime:   1.5 + rand.Float64(), // Rest 1.5-2.5 seconds max
	}
	ai.behaviorTree = ai.buildBehaviorTree()
	return ai
}

// buildBehaviorTree creates the AI decision tree
func (ai *AIPlayer) buildBehaviorTree() bt.Node {
	// Behavior tree for star-collecting game:
	// 1. If energy is critical (<20%), return to base
	// 2. If energy is low (<35%) and on base and haven't rested too long, rest briefly
	// 3. Otherwise, chase nearest star
	// 4. Avoid explosions (solid stars about to explode)

	return bt.New(
		bt.Selector,
		// Priority 1: Critical energy - must return to base
		bt.New(
			bt.Sequence,
			ai.checkCriticalEnergy(),
			ai.moveToHomeBase(),
		),
		// Priority 2: Low energy and on base - rest briefly (but not forever!)
		bt.New(
			bt.Sequence,
			ai.checkLowEnergy(),
			ai.checkOnBase(),
			ai.checkNotRestedTooLong(),
			ai.stayOnBase(),
		),
		// Priority 3: Chase stars
		bt.New(
			bt.Sequence,
			ai.findNearestStar(),
			ai.moveTowardsStar(),
		),
		// Fallback: Wander
		ai.wander(),
	)
}

// Update runs the AI logic
func (ai *AIPlayer) Update(dt float64) {
	// Track rest time - reset when not on base
	if !ai.physics.IsPlayerOnHomeBase(ai.playerID) {
		ai.restTimer = 0
		// Also randomize next rest duration for variety
		ai.maxRestTime = 1.5 + rand.Float64()
	}

	// Add some reaction delay based on difficulty (easier = slower reactions)
	ai.decisionTimer += dt
	reactionTime := 0.1 + (1.0-ai.difficulty)*0.2 // 0.1s (hard) to 0.3s (easy)

	if ai.decisionTimer >= reactionTime {
		ai.decisionTimer = 0
		// Run behavior tree
		ai.behaviorTree.Tick()
	}
}

// Behavior tree node implementations

func (ai *AIPlayer) checkCriticalEnergy() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		if *ai.energy < 0.20 {
			return bt.Success, nil
		}
		return bt.Failure, nil
	})
}

func (ai *AIPlayer) checkLowEnergy() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		// Only consider "low" if below 35% - gives AI more aggression
		if *ai.energy < 0.35 {
			return bt.Success, nil
		}
		return bt.Failure, nil
	})
}

func (ai *AIPlayer) checkNotRestedTooLong() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		// If we've rested enough, fail so we go chase stars
		if ai.restTimer >= ai.maxRestTime {
			return bt.Failure, nil
		}
		return bt.Success, nil
	})
}

func (ai *AIPlayer) checkOnBase() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		if ai.physics.IsPlayerOnHomeBase(ai.playerID) {
			return bt.Success, nil
		}
		return bt.Failure, nil
	})
}

func (ai *AIPlayer) stayOnBase() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		// Stay put - don't move, but track how long we've been resting
		ai.restTimer += 0.1 // Approximate dt based on reaction time
		ai.physics.MovePlayer(ai.playerID, 0, 0)
		return bt.Success, nil
	})
}

func (ai *AIPlayer) moveToHomeBase() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		base := ai.physics.GetHomeBase(ai.playerID)
		if base == nil {
			return bt.Failure, nil
		}

		px, py := ai.physics.GetPlayerPosition(ai.playerID)
		baseCenterX := base.X + base.Width/2
		baseCenterY := base.Y + base.Height/2

		// Calculate direction to base
		dx := baseCenterX - px
		dy := baseCenterY - py

		// Normalize
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist > 1 {
			dx /= dist
			dy /= dist
		}

		// Add some imprecision based on difficulty
		if ai.difficulty < 1.0 {
			dx += (rand.Float64() - 0.5) * (1.0 - ai.difficulty) * 0.5
			dy += (rand.Float64() - 0.5) * (1.0 - ai.difficulty) * 0.5
		}

		ai.physics.MovePlayer(ai.playerID, dx, dy)
		return bt.Running, nil
	})
}

func (ai *AIPlayer) findNearestStar() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		stars := ai.physics.GetAllStars()
		if len(stars) == 0 {
			ai.targetStarID = ""
			return bt.Failure, nil
		}

		px, py := ai.physics.GetPlayerPosition(ai.playerID)
		nearestDist := math.MaxFloat64
		nearestID := ""

		for id, star := range stars {
			// Avoid solid stars that are about to explode (check age via IsSolid)
			// Solid stars have been around > 5 seconds, explode at 10
			if star.IsSolid && ai.difficulty > 0.3 {
				// Smart AI avoids old solid stars
				continue
			}

			dx := star.X - px
			dy := star.Y - py
			dist := math.Sqrt(dx*dx + dy*dy)

			if dist < nearestDist {
				nearestDist = dist
				nearestID = id
			}
		}

		if nearestID == "" {
			// All stars are dangerous, pick any
			for id := range stars {
				nearestID = id
				break
			}
		}

		ai.targetStarID = nearestID
		return bt.Success, nil
	})
}

func (ai *AIPlayer) moveTowardsStar() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		if ai.targetStarID == "" {
			return bt.Failure, nil
		}

		starX, starY, _, exists := ai.physics.GetStarPosition(ai.targetStarID)
		if !exists {
			ai.targetStarID = ""
			return bt.Failure, nil
		}

		px, py := ai.physics.GetPlayerPosition(ai.playerID)

		// Predict star movement slightly for harder difficulty
		// (stars move, so lead the target)
		predictionFactor := ai.difficulty * 0.3

		// Calculate direction to star
		dx := starX - px
		dy := starY - py

		// Add prediction - assume star is moving down
		dy += predictionFactor * 20

		// Normalize
		dist := math.Sqrt(dx*dx + dy*dy)
		if dist > 1 {
			dx /= dist
			dy /= dist
		}

		// Add some imprecision based on difficulty
		if ai.difficulty < 1.0 {
			imprecision := (1.0 - ai.difficulty) * 0.4
			dx += (rand.Float64() - 0.5) * imprecision
			dy += (rand.Float64() - 0.5) * imprecision
		}

		ai.physics.MovePlayer(ai.playerID, dx, dy)
		return bt.Running, nil
	})
}

func (ai *AIPlayer) wander() bt.Node {
	return bt.New(func(children []bt.Node) (bt.Status, error) {
		// Random movement when nothing else to do
		dx := rand.Float64()*2 - 1
		dy := rand.Float64()*2 - 1
		ai.physics.MovePlayer(ai.playerID, dx, dy)
		return bt.Running, nil
	})
}

// SetDifficulty adjusts the AI difficulty
func (ai *AIPlayer) SetDifficulty(difficulty float64) {
	ai.difficulty = difficulty
}
