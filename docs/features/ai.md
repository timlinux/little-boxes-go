# AI Opponent

Little Boxes features an intelligent AI opponent powered by behaviour trees.

## Behaviour Tree Architecture

The AI uses the [go-behaviortree](https://github.com/joeycumines/go-behaviortree) library to make decisions. Behaviour trees provide:

- **Modularity**: Easy to add/modify behaviours
- **Predictability**: Consistent decision-making
- **Priority-based**: Higher priority actions take precedence

## Decision Priorities

The AI evaluates behaviours in this order:

### 1. Critical Energy Recovery (Highest Priority)

When energy drops below 20%, the AI immediately returns to its home base.

```
If energy < 20% → Move towards home base
```

This ensures the AI doesn't "die" from poor energy management.

### 2. Low Energy Rest

When energy is below 35% and the AI is on its base, it rests briefly (1.5-2.5 seconds) to recover energy.

```
If energy < 35% AND on_base → Rest for 1.5-2.5 seconds
```

The rest duration is randomised for more natural behaviour.

### 3. Star Collection

The AI identifies and chases the nearest collectible star.

```
Find nearest star → Move towards it → Collect
```

The AI considers:

- Star distance
- Star movement prediction (at higher difficulty)
- Solid stars (potential danger)

### 4. Wander (Lowest Priority)

When no other actions are applicable, the AI wanders randomly to explore the game area.

```
No other actions → Move in random direction
```

## Difficulty Settings

The AI's difficulty can be configured:

| Parameter | Easy | Medium | Hard |
|-----------|------|--------|------|
| Reaction Time | 0.3s | 0.2s | 0.1s |
| Movement Precision | Low | Medium | High |
| Star Prediction | No | Some | Yes |
| Danger Avoidance | No | Some | Yes |

Default difficulty is 0.7 (medium-hard).

## Behaviour Details

### Movement

The AI calculates direction vectors towards its target and applies:

```go
direction := target.Sub(position).Normalize()
velocity := direction.Scale(speed)
```

At lower difficulty, random offset is added to make movement imprecise.

### Star Prediction

At difficulty > 0.5, the AI predicts where moving stars will be:

```go
predictedPosition := star.Position.Add(star.Velocity.Scale(predictionTime))
```

This helps the AI intercept rather than chase stars.

### Danger Avoidance

At difficulty > 0.3, the AI avoids solid stars (which are about to explode):

```go
if star.IsSolid && distance < dangerRadius {
    avoid(star)
}
```

### Energy Stealing

The AI may attempt to enter the opponent's base to steal energy:

```go
if opponent.Energy > 0.3 && own.Energy > 0.5 {
    considerAttacking()
}
```

This adds an offensive dimension to the AI strategy.

## State Machine

The AI maintains internal state:

```
┌─────────────┐
│   SEEKING   │←─────────────────┐
└──────┬──────┘                  │
       │ found star              │ collected/lost
       ▼                         │
┌─────────────┐                  │
│  CHASING    │──────────────────┤
└──────┬──────┘                  │
       │ low energy              │
       ▼                         │
┌─────────────┐                  │
│  RETURNING  │──────────────────┤
└──────┬──────┘                  │
       │ on base                 │
       ▼                         │
┌─────────────┐                  │
│   RESTING   │──────────────────┘
└─────────────┘
```

## Code Example

Here's a simplified example of the behaviour tree structure:

```go
tree := behaviortree.New(
    behaviortree.Selector(
        // Priority 1: Critical energy recovery
        behaviortree.Sequence(
            CheckCriticalEnergy,
            ReturnToBase,
        ),
        // Priority 2: Low energy rest
        behaviortree.Sequence(
            CheckLowEnergy,
            CheckOnBase,
            Rest,
        ),
        // Priority 3: Star collection
        behaviortree.Sequence(
            FindNearestStar,
            ChasesStar,
        ),
        // Priority 4: Wander
        Wander,
    ),
)
```

## Tuning Tips

If the AI feels too easy or hard:

1. **Too Easy**: Increase difficulty value towards 1.0
2. **Too Hard**: Decrease difficulty value towards 0.0
3. **Too Passive**: Reduce rest timer thresholds
4. **Too Aggressive**: Increase energy thresholds for returning home

## Future Improvements

Planned AI enhancements:

- Learning from player behaviour
- Multiple AI personalities
- Cooperative AI for team modes
- Configurable via settings menu
