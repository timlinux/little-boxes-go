# Terminal Interface

The terminal user interface (TUI) is the primary way to play Little Boxes.

## Requirements

- A terminal emulator with Unicode support
- Recommended: 80x24 minimum terminal size
- Best experience: 120x40 or larger

## Visual Elements

### Game Area

The main game area displays:

- **Player orbs**: Circular shapes representing each player
- **Stars**: Animated shapes that fall from the top
- **Home bases**: Rectangular areas at the bottom corners
- **Particles**: Explosion effects when stars are collected

### HUD (Heads-Up Display)

The top bar shows:

```
P1: 15  Energy: ████████░░░░  Round 2 | Stars: 12/30  ████████████  Energy:  23 :P2
```

- Player scores
- Energy bars with colour coding:
    - Green: > 60%
    - Yellow: 30-60%
    - Red: < 30%
- Current round
- Stars collected / total

### Colour Scheme

| Element | Colour |
|---------|--------|
| Player 1 | Cyan |
| Player 2 | Magenta |
| Base 1 (defended) | Cyan |
| Base 2 (defended) | Magenta |
| Base (undefended) | Red |
| Outline stars | Yellow |
| Solid stars | Orange |
| Particles | Orange |
| Border | Gray |

## Braille Rendering

Little Boxes uses Unicode braille patterns (U+2800 to U+28FF) for high-resolution graphics.

### How It Works

Each terminal cell can display a braille character with up to 8 dots:

```
┌───┐
│⡀⢀│  Dot positions:
│⡀⢀│  0 3
│⡀⢀│  1 4
│⡀⢀│  2 5
└───┘  6 7
```

This gives 2x4 subcell resolution per character cell.

### Drawing Primitives

The braille canvas supports:

- **Lines**: Bresenham's line algorithm
- **Circles**: Midpoint circle algorithm
- **Filled shapes**: Flood fill and scanline
- **Stars**: Multi-point star shapes
- **Text**: Bitmap font rendering

## Screen Types

### Menu Screen

![Menu Screen](../assets/images/menu.png)

Features:

- Braille-rendered "LITTLE BOXES" title
- Decorative star decorations
- Menu item selection with visual feedback

### Game Screen

The main gameplay screen with:

- Real-time physics simulation
- Smooth 30 FPS animation
- Particle effects

### Celebration Screen

Shown between rounds:

- "VS" display with player scores
- Crown for the leading player
- "NEXT ROUND" button

### Game Over Screen

![Game Over Screen](../assets/images/gameover.png)

Shows:

- "GAME OVER" title
- Winner announcement with trophy
- Final statistics
- "PLAY AGAIN" option

## Performance

The terminal interface is optimised for performance:

- **Double buffering**: Prevents flicker
- **Dirty rectangle tracking**: Only updates changed cells
- **Cached character computation**: Reuses calculated braille characters
- **30 FPS target**: Smooth gameplay without excessive CPU use

## Keyboard Input

The TUI uses non-blocking keyboard input with support for:

- Simultaneous key presses
- Key repeat handling
- Mouse input (for Player 1)

## Accessibility

While the game is visually oriented, it includes:

- High contrast colours
- Clear visual feedback for game events
- Sound effects (optional) for important actions
