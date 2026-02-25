package frontend

import (
	"math"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/timlinux/little-boxes/backend"
	"github.com/timlinux/little-boxes/frontend/physics"
)

func (ui *TcellUI) gameLoop() {
	ticker := time.NewTicker(ui.frameRate)
	defer ticker.Stop()

	for ui.running {
		<-ticker.C

		now := time.Now()
		dt := now.Sub(ui.lastUpdate).Seconds()
		ui.lastUpdate = now

		if ui.currentScreen == UIScreenPlaying {
			ui.update(dt)
		}

		ui.render()
	}
}

func (ui *TcellUI) update(dt float64) {
	// Update physics
	ui.physics.Update(dt)

	// Update AI player if playing against computer
	if ui.aiPlayer != nil {
		ui.aiPlayer.Update(dt)
	}

	// Check for player-to-player collision (only if both are off their bases)
	p1OnBase := ui.physics.IsPlayerOnHomeBase(1)
	p2OnBase := ui.physics.IsPlayerOnHomeBase(2)

	// Sound triggers for entering/leaving base
	if p1OnBase && !ui.player1WasOnBase {
		ui.audio.Play(SoundArriveBase)
	} else if !p1OnBase && ui.player1WasOnBase {
		ui.audio.Play(SoundLeaveBase)
	}
	if p2OnBase && !ui.player2WasOnBase {
		ui.audio.Play(SoundArriveBase)
	} else if !p2OnBase && ui.player2WasOnBase {
		ui.audio.Play(SoundLeaveBase)
	}
	ui.player1WasOnBase = p1OnBase
	ui.player2WasOnBase = p2OnBase

	if !p1OnBase && !p2OnBase {
		colliding, collisionX, collisionY := ui.physics.CheckPlayerCollision()
		if colliding && !ui.playersColliding {
			// New collision - create massive sparks and repel
			ui.physics.CreateExplosion(collisionX, collisionY, 30) // Massive sparks

			// Repel the players
			ui.physics.RepelPlayers(300.0) // Strong repulsion force

			// Both players lose 0.1 energy
			ui.player1Energy -= 0.1
			if ui.player1Energy < 0 {
				ui.player1Energy = 0
			}
			ui.player2Energy -= 0.1
			if ui.player2Energy < 0 {
				ui.player2Energy = 0
			}

			ui.playersColliding = true
		} else if !colliding {
			ui.playersColliding = false
		}
	} else {
		ui.playersColliding = false
	}

	// Spawn stars
	ui.starSpawnTimer += dt
	spawnInterval := ui.config.InitialSpawnRate - float64(ui.starSpawnCount)*ui.config.SpawnRateDecrement
	if spawnInterval < ui.config.MinSpawnRate {
		spawnInterval = ui.config.MinSpawnRate
	}

	if ui.starSpawnTimer >= spawnInterval && ui.starSpawnCount < ui.config.StarsPerRound {
		ui.spawnStar()
		ui.starSpawnTimer = 0
		ui.starSpawnCount++
	}

	// Update player states - ENERGY MECHANICS
	for playerID := 1; playerID <= 2; playerID++ {
		onBase := ui.physics.IsPlayerOnHomeBase(playerID)
		onOpponentBase := ui.physics.IsPlayerOnOpponentBase(playerID)
		energy := ui.getPlayerEnergy(playerID)

		if onBase {
			// On home base: slowly regenerate energy (but not from stars)
			// Reset energy timer when on base
			ui.setPlayerEnergyTimer(playerID, 0)
			newEnergy := energy + 0.02*dt // Slow regen on base
			if newEnergy > 1.0 {
				newEnergy = 1.0
			}
			ui.setPlayerEnergy(playerID, newEnergy)
		} else {
			// Off home base: energy depletes at 0.01 units every 100ms
			timer := ui.getPlayerEnergyTimer(playerID)
			timer += dt

			// Check if 100ms has elapsed
			if timer >= 0.1 {
				// Deplete energy by 0.01 (1% per tick, 10 ticks per second = 10% per second)
				depletionAmount := 0.01
				newEnergy := energy - depletionAmount
				if newEnergy < 0 {
					newEnergy = 0
				}
				ui.setPlayerEnergy(playerID, newEnergy)
				timer -= 0.1 // Reset timer, keeping any overflow
			}
			ui.setPlayerEnergyTimer(playerID, timer)

			// Check for star collection - ONLY when off home base
			starID := ui.physics.CheckStarCollision(playerID)
			if starID != "" {
				ui.collectStar(playerID, starID)
			}

			// Energy stealing: if on opponent's base
			if onOpponentBase {
				opponentID := 3 - playerID // Player 1 -> 2, Player 2 -> 1
				opponentOnTheirBase := ui.physics.IsPlayerOnHomeBase(opponentID)
				stealAmount := 0.1 * dt // 0.1 per second

				if opponentOnTheirBase {
					// Opponent is defending their base - attacker loses energy to defender
					if energy > 0 {
						actualSteal := stealAmount
						if actualSteal > energy {
							actualSteal = energy
						}
						// Attacker loses energy
						ui.setPlayerEnergy(playerID, energy-actualSteal)
						// Defender gains energy
						opponentEnergy := ui.getPlayerEnergy(opponentID)
						newOpponentEnergy := opponentEnergy + actualSteal
						if newOpponentEnergy > 1.0 {
							newOpponentEnergy = 1.0
						}
						ui.setPlayerEnergy(opponentID, newOpponentEnergy)
					}
				} else {
					// Opponent is away - steal their energy
					opponentEnergy := ui.getPlayerEnergy(opponentID)
					if opponentEnergy > 0 {
						actualSteal := stealAmount
						if actualSteal > opponentEnergy {
							actualSteal = opponentEnergy
						}
						// Take from opponent
						ui.setPlayerEnergy(opponentID, opponentEnergy-actualSteal)
						// Give to attacker
						newEnergy := energy + actualSteal
						if newEnergy > 1.0 {
							newEnergy = 1.0
						}
						ui.setPlayerEnergy(playerID, newEnergy)
					}
				}
			}
		}
	}

	// Check for expired stars (explosions)
	expired := ui.physics.GetExpiredStars()
	for _, id := range expired {
		ui.handleStarExplosion(id)
		ui.physics.RemoveStar(id)
		// Only count toward round completion if this was an originally spawned star
		if ui.removeStarID(id) {
			ui.starsCollected++
		}
	}

	// Check game over conditions
	if ui.player1Energy <= 0 && ui.player2Energy <= 0 {
		ui.winner = 0 // Draw
		ui.currentScreen = UIScreenGameOver
		ui.audio.Play(SoundGameOver)
	} else if ui.player1Energy <= 0 {
		ui.player2Score += 5 // Bonus
		ui.winner = 2
		ui.currentScreen = UIScreenGameOver
		ui.audio.Play(SoundGameOver)
	} else if ui.player2Energy <= 0 {
		ui.player1Score += 5 // Bonus
		ui.winner = 1
		ui.currentScreen = UIScreenGameOver
		ui.audio.Play(SoundGameOver)
	}

	// Check round completion
	if ui.starsCollected >= ui.config.StarsPerRound && len(ui.starIDs) == 0 {
		// Determine round winner by score (higher score wins the round)
		// Winner gets energy topped up
		if ui.player1Score > ui.player2Score {
			ui.player1Energy = 1.0
		} else if ui.player2Score > ui.player1Score {
			ui.player2Energy = 1.0
		}
		// If tied, neither gets topped up
		ui.currentScreen = UIScreenCelebration
		ui.audio.Play(SoundRoundComplete)
	}
}

// Energy helper functions

func (ui *TcellUI) getPlayerEnergy(playerID int) float64 {
	if playerID == 1 {
		return ui.player1Energy
	}
	return ui.player2Energy
}

func (ui *TcellUI) setPlayerEnergy(playerID int, energy float64) {
	if playerID == 1 {
		ui.player1Energy = energy
	} else {
		ui.player2Energy = energy
	}
}

func (ui *TcellUI) getPlayerEnergyTimer(playerID int) float64 {
	if playerID == 1 {
		return ui.player1EnergyTimer
	}
	return ui.player2EnergyTimer
}

func (ui *TcellUI) setPlayerEnergyTimer(playerID int, timer float64) {
	if playerID == 1 {
		ui.player1EnergyTimer = timer
	} else {
		ui.player2EnergyTimer = timer
	}
}

// Star management functions

func (ui *TcellUI) spawnStar() {
	id := uuid.New().String()[:8]
	x := rand.Float64() * ui.config.ViewportWidth
	pattern := backend.MovementPattern(rand.Intn(3))

	ui.physics.AddStar(id, x, 0, pattern)
	ui.starIDs = append(ui.starIDs, id)
}

func (ui *TcellUI) collectStar(playerID int, starID string) {
	// Get star position and state before removing it (for explosion)
	starX, starY, isSolid, exists := ui.physics.GetStarPosition(starID)
	if !exists {
		return
	}

	// Create explosion at star position with matching color
	particleType := physics.ParticleTypeStar
	if isSolid {
		particleType = physics.ParticleTypeStarSolid
	}
	ui.physics.CreateExplosionWithType(starX, starY, 15, particleType)

	// Play gobble sound
	ui.audio.Play(SoundGobble)

	// Calculate points based on distance from home base
	dist := ui.physics.GetDistanceFromHomeBase(playerID)
	maxDist := math.Sqrt(ui.config.ViewportWidth*ui.config.ViewportWidth +
		ui.config.ViewportHeight*ui.config.ViewportHeight)
	points := 1 + int(4*dist/maxDist)
	if points > 5 {
		points = 5
	}

	// Add score and REPLENISH ENERGY (only when NOT on home base)
	if playerID == 1 {
		ui.player1Score += points
		ui.player1Energy += ui.config.StarCollectionValue
		if ui.player1Energy > 1.0 {
			ui.player1Energy = 1.0
		}
	} else {
		ui.player2Score += points
		ui.player2Energy += ui.config.StarCollectionValue
		if ui.player2Energy > 1.0 {
			ui.player2Energy = 1.0
		}
	}

	ui.physics.RemoveStar(starID)
	// Only count toward round completion if this was an originally spawned star
	if ui.removeStarID(starID) {
		ui.starsCollected++
	}
}

func (ui *TcellUI) removeStarID(id string) bool {
	for i, sid := range ui.starIDs {
		if sid == id {
			ui.starIDs = append(ui.starIDs[:i], ui.starIDs[i+1:]...)
			return true
		}
	}
	return false
}

func (ui *TcellUI) handleStarExplosion(starID string) {
	x, y, _, exists := ui.physics.GetStarPosition(starID)
	if !exists {
		return
	}

	explosionRadius := ui.config.StarSize * 5

	for playerID := 1; playerID <= 2; playerID++ {
		if ui.physics.IsPlayerOnHomeBase(playerID) {
			continue // Safe on home base
		}

		px, py := ui.physics.GetPlayerPosition(playerID)
		dx := px - x
		dy := py - y
		distSq := dx*dx + dy*dy

		if distSq < explosionRadius*explosionRadius {
			// Damage based on distance
			damage := 0.2 * (1 - distSq/(explosionRadius*explosionRadius))
			energy := ui.getPlayerEnergy(playerID)
			newEnergy := energy - damage
			if newEnergy < 0 {
				newEnergy = 0
			}
			ui.setPlayerEnergy(playerID, newEnergy)
		}
	}
}

// Game state management

func (ui *TcellUI) startGame() {
	ui.currentScreen = UIScreenPlaying
	ui.round = 1
	ui.player1Energy = 1.0
	ui.player2Energy = 1.0
	ui.player1Score = 0
	ui.player2Score = 0
	ui.starsCollected = 0
	ui.starSpawnCount = 0
	ui.starSpawnTimer = 0
	ui.starIDs = make([]string, 0)
	ui.physics.Reset()
	ui.physics.InitializePlayers(ui.config)

	// Initialize AI player if playing against computer
	if ui.gameMode == GameModeVsComputer {
		ui.aiPlayer = NewAIPlayer(2, ui.physics, &ui.player2Energy, ui.aiDifficulty)
	} else {
		ui.aiPlayer = nil
	}
}

func (ui *TcellUI) startNextRound() {
	ui.currentScreen = UIScreenPlaying
	ui.round++
	ui.starsCollected = 0
	ui.starSpawnCount = 0
	ui.starSpawnTimer = 0
	ui.starIDs = make([]string, 0)
	// Energy already topped up for round winner during round completion
	// Just reset energy timers
	ui.player1EnergyTimer = 0
	ui.player2EnergyTimer = 0
	ui.physics.Reset()
	ui.physics.InitializePlayers(ui.config)

	// Re-initialize AI player for the new round if playing against computer
	if ui.gameMode == GameModeVsComputer {
		ui.aiPlayer = NewAIPlayer(2, ui.physics, &ui.player2Energy, ui.aiDifficulty)
	}
}

func (ui *TcellUI) resetGame() {
	ui.round = 0
	ui.player1Energy = 1.0
	ui.player2Energy = 1.0
	ui.player1EnergyTimer = 0
	ui.player2EnergyTimer = 0
	ui.player1Score = 0
	ui.player2Score = 0
	ui.starsCollected = 0
	ui.starSpawnCount = 0
	ui.winner = 0
	ui.starIDs = make([]string, 0)
	ui.physics.Reset()
	ui.physics.InitializePlayers(ui.config)
	ui.aiPlayer = nil
}
