# Game Mechanics

A deep dive into how Little Boxes works under the hood.

## Star System

### Spawning

Stars spawn according to these rules:

| Parameter | Value |
|-----------|-------|
| Stars per round | 30 |
| Initial spawn rate | 2.0 seconds |
| Minimum spawn rate | 0.3 seconds |
| Rate decrease per star | 0.05 seconds |

As more stars spawn, the spawn rate decreases:

```
spawn_rate = max(0.3, 2.0 - (stars_spawned × 0.05))
```

### Lifetime

Stars progress through phases:

| Phase | Duration | Appearance |
|-------|----------|------------|
| Normal | 0-5 seconds | Outline (unfilled) |
| Solid | 5-10 seconds | Filled |
| Explosion | After 10 seconds | Particle burst |

### Movement Patterns

Stars move in one of three patterns:

#### Sine Wave

```
x += sin(time × frequency) × amplitude
y += fall_speed
```

Smooth, predictable oscillation.

#### Erratic

```
if random() < 0.1:
    direction += random_offset
x += direction.x × speed
y += direction.y × speed
```

Random direction changes (10% chance per frame).

#### Zigzag

```
if time_since_last_reversal > reversal_period:
    direction.x = -direction.x
x += direction.x × speed
y += fall_speed
```

Sharp, periodic direction reversals.

### Pulsing

Stars pulse in size:

```
scale = base_scale + sin(time × pulse_frequency) × 0.3
```

Scale varies from 0.7× to 1.3× base size.

### Bouncing

Stars bounce off screen edges:

- Horizontal edges: Reverse X velocity
- May change movement pattern on bounce

## Scoring System

### Distance-Based Points

Points are calculated based on distance from home base:

```
distance_ratio = distance_from_base / max_distance
points = 1 + floor(4 × distance_ratio)
```

| Distance Ratio | Points |
|----------------|--------|
| 0-20% | 1 |
| 20-40% | 2 |
| 40-60% | 3 |
| 60-80% | 4 |
| 80-100% | 5 |

### Victory Bonus

When a player's energy reaches zero:

- Surviving player receives **+5 bonus points**
- Game ends immediately

## Energy System

### Depletion

Energy depletes when the player is off their home base:

```
energy -= depletion_rate × round_multiplier × delta_time
```

| Round | Effective Rate |
|-------|----------------|
| 1 | 1× base rate |
| 2 | 2× base rate |
| 3 | 3× base rate |
| etc. | etc. |

Base depletion: ~10% per second in Round 1.

### Restoration

Energy is restored by collecting stars (when off base):

```
energy += 0.1  // 10% per star
energy = min(energy, 1.0)  // Cap at 100%
```

### Regeneration

When on home base, slow regeneration occurs:

```
energy += 0.02 × delta_time  // 2% per second
```

### Energy Stealing

When in opponent's base:

```
stolen = min(0.1 × delta_time, opponent.energy)
opponent.energy -= stolen
player.energy += stolen
player.energy = min(player.energy, 1.0)
```

## Collision Detection

### Player-Star Collision

Uses 16-point circle sampling:

```go
for i := 0; i < 16; i++ {
    angle := float64(i) * 2 * math.Pi / 16
    px := player.X + player.Radius * math.Cos(angle)
    py := player.Y + player.Radius * math.Sin(angle)
    if pointInStar(px, py, star) {
        return true
    }
}
```

This provides accurate collision detection for circular shapes.

### Player-Base Collision

Simple rectangle-circle overlap:

```go
func playerOnBase(player, base) bool {
    closestX := clamp(player.X, base.X, base.X + base.Width)
    closestY := clamp(player.Y, base.Y, base.Y + base.Height)
    distance := sqrt((player.X - closestX)² + (player.Y - closestY)²)
    return distance < player.Radius
}
```

## Particle System

### Creation

When a star is collected, particles are spawned:

```go
for i := 0; i < 15; i++ {
    angle := random() * 2 * math.Pi
    speed := 50 + random() * 100
    particle := Particle{
        X: star.X,
        Y: star.Y,
        VX: cos(angle) * speed,
        VY: sin(angle) * speed,
        Life: 0.5 + random() * 1.5,
        Size: 1 + random() * 2,
    }
}
```

### Physics

Particles are subject to:

```go
// Gravity
particle.VY += 100 * deltaTime

// Movement
particle.X += particle.VX * deltaTime
particle.Y += particle.VY * deltaTime

// Wall bounce (with energy loss)
if particle.X < 0 || particle.X > width {
    particle.VX *= -0.6
}
if particle.Y > height {
    particle.VY *= -0.5
    particle.VX *= 0.8  // Friction
}

// Life decay
particle.Life -= deltaTime
```

### Star Division

When a particle hits a star:

```go
if star.Radius >= 4 {  // Minimum size check
    newRadius := star.Radius / 2
    star1 := Star{...star, Radius: newRadius, VX: -50}
    star2 := Star{...star, Radius: newRadius, VX: +50}
    // Original star is removed, two new stars added
}
```

## Player Scaling

Players scale based on their score:

```go
if score < 20 {
    scale := 1.0 + (score / 20.0)  // 1.0 to 2.0
} else {
    scale := 2.0 - ((score - 20) / 40.0)  // 2.0 to 0.5
    scale = max(scale, 0.5)
}
```

This provides visual feedback and affects gameplay (larger = easier to collect, smaller = harder to hit).

## Round Progression

When a round ends (all stars collected):

1. Celebration screen shown
2. Players return to bases
3. Energy levels preserved
4. Round counter increments
5. Spawn rate resets but minimum is lower
6. Energy depletion multiplier increases
