# How to Play

This guide covers everything you need to know to play Little Boxes.

## Objective

**Deplete your opponent's energy to zero while keeping yours above zero.**

You accomplish this by:

1. Collecting stars to restore your energy
2. Managing when to leave and return to your base
3. Optionally attacking your opponent's base

## Game Flow

### 1. Start

Both players begin on their home bases with full energy (100%).

### 2. Collect Stars

Stars fall from the top of the screen. Move your orb to touch them:

- **You must be OFF your base to collect stars**
- Each star collected restores 10% energy
- Stars award 1-5 points based on distance from your base

### 3. Manage Energy

While off your base, your energy drains over time:

- Round 1: ~10% per second
- Higher rounds: Faster drain

Return to your base to:

- Stop energy drain
- Slowly regenerate energy
- Stay safe from explosions

### 4. Survive Explosions

Stars that aren't collected will explode after 10 seconds:

- 0-5 seconds: Outline star (safe phase)
- 5-10 seconds: Solid star (warning phase)
- After 10 seconds: EXPLOSION!

Players ON their base are immune to explosion damage.

### 5. Complete Rounds

A round ends when all 30 stars have been collected. Then:

- Celebration screen shows current scores
- Press ENTER to start the next round
- Difficulty increases each round

### 6. Win

The game ends when one player's energy reaches zero:

- The surviving player wins
- Winner gets +5 bonus points
- Final statistics displayed

## Controls Reference

### Player 1

| Input | Action |
|-------|--------|
| ++w++ | Move up |
| ++s++ | Move down |
| ++a++ | Move left |
| ++d++ | Move right |
| Mouse move | Move towards cursor |

### Player 2 (vs Human)

| Input | Action |
|-------|--------|
| ++arrow-up++ | Move up |
| ++arrow-down++ | Move down |
| ++arrow-left++ | Move left |
| ++arrow-right++ | Move right |

### Menu & General

| Input | Action |
|-------|--------|
| ++arrow-up++ / ++k++ | Menu: Move up |
| ++arrow-down++ / ++j++ | Menu: Move down |
| ++enter++ | Select / Continue |
| ++esc++ | Return to menu |
| ++q++ | Quit game |

## Visual Guide

### Understanding the HUD

```
P1: 15  Energy: ████████░░░░  Round 2 | Stars: 12/30  ████████████  Energy:  23 :P2
│    │         │                      │                │            │
│    │         │                      │                │            └─ P2 score
│    │         │                      │                └─ P2 energy bar
│    │         │                      └─ Stars collected this round
│    │         └─ P1 energy bar
│    └─ P1 score
└─ Player 1 label
```

### Energy Bar Colours

| Colour | Energy Level | Meaning |
|--------|--------------|---------|
| Green | > 60% | Healthy |
| Yellow | 30-60% | Caution |
| Red | < 30% | Danger! |

### Star Colours

| Colour | State | Time Remaining |
|--------|-------|----------------|
| Yellow (outline) | Normal | 5-10 seconds |
| Orange (solid) | Warning | 0-5 seconds |
| Orange (particles) | Exploded | N/A |

### Base Colours

| Colour | State |
|--------|-------|
| Cyan (P1) / Magenta (P2) | Player on base (defended) |
| Red | Player away (undefended) |

## Tips for New Players

!!! tip "Don't Stay Out Too Long"
    It's tempting to collect many stars in one trip, but your energy drains fast. Make short, efficient trips.

!!! tip "Watch Star Colours"
    When a star turns solid (orange), it's about to explode. Either collect it quickly or stay away!

!!! tip "Use Your Base"
    Your base is your safe zone. When in doubt, return home.

!!! tip "Score vs Survival"
    High scores from distant stars are nice, but staying alive is more important. Don't get greedy!

## Advanced Techniques

### Energy Stealing

You can enter your opponent's base to steal their energy:

- Drain their energy at 10% per second
- Stolen energy is added to yours
- Risky! Your own base might become undefended

### Particle Chain Reactions

When explosion particles hit other stars, those stars split into two smaller stars. This can create chain reactions that:

- Generate more stars to collect
- Create more explosions to avoid
- Make the game more chaotic (and fun!)

### Spawn Camping

Stars spawn at the top of the screen. Staying high up lets you:

- Collect stars before opponents
- But you're far from your base
- High risk, high reward strategy
