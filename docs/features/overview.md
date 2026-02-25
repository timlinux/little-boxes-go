# Features Overview

Little Boxes is packed with features that make it a unique and engaging arcade experience.

## Beautiful Terminal Graphics

### Braille Subcell Rendering

Little Boxes uses Unicode braille characters to achieve high-resolution graphics in the terminal. Each terminal character cell can display 2x4 dots, giving 8x the resolution of standard character-based graphics.

```
Standard character: 1x1 resolution per cell
Braille rendering:  2x4 resolution per cell (8x improvement!)
```

This allows for smooth curves, detailed shapes, and fluid animations.

### Double Buffering

The game uses double buffering to prevent screen tearing and flickering:

1. Draw to a back buffer
2. Compare with front buffer
3. Only update changed cells
4. Swap buffers

This results in silky smooth 30 FPS gameplay.

### Particle Effects

When stars are collected, they explode into particles that:

- Fall with realistic gravity
- Bounce off walls and floor
- Fade out over time
- Can split other stars on collision!

## Engaging Gameplay

### Progressive Difficulty

Each round gets harder:

- Stars spawn faster
- Energy drains quicker
- More strategic decisions required

### Distance-Based Scoring

The scoring system rewards risk-taking:

| Distance from Base | Points |
|-------------------|--------|
| Close | 1 point |
| Medium | 2-3 points |
| Far | 4-5 points |

### Energy Management

Your base energy is the core strategic element:

- **On Base**: Safe, energy regenerates, but can't collect stars
- **Off Base**: Can collect stars, but energy drains
- **Collecting Stars**: Restores energy when off base

## Smart AI Opponent

The AI uses a behaviour tree with priorities:

1. **Critical Energy**: Return to base immediately when < 20%
2. **Low Energy Rest**: Stay on base briefly when recovering
3. **Star Collection**: Chase the nearest collectible star
4. **Wander**: Random movement when nothing else to do

The AI also:

- Avoids solid stars (about to explode)
- Predicts star movement at higher difficulties
- Has configurable reaction time and accuracy

## Physics Engine

### Star Movement Patterns

Stars don't just fall straight down. They move in various patterns:

- **Sine Wave**: Smooth oscillating motion
- **Erratic**: Random direction changes
- **Zigzag**: Sharp periodic reversals

### Star Pulsing

Stars pulse in size from 0.7x to 1.3x their base size, creating visual variety and making collection timing interesting.

### Collision Detection

Precise collision detection uses 16-point sampling around the player circle for accurate star collection.

## Cross-Platform

Little Boxes runs on:

- Linux (primary development platform)
- macOS (Intel and Apple Silicon)
- Windows

The Nix flake ensures reproducible builds across all platforms.

## Web Interface

A React-based web interface is also available for playing in the browser:

- Canvas-based rendering
- Chakra UI components
- Responsive design
- Dark theme

## Statistics Tracking

Your game statistics are saved between sessions:

- Total stars collected
- Wins per player
- High scores
- Games played

Statistics are stored in `~/.config/little-boxes/stats.json`.
