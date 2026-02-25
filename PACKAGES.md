# Little Boxes - Package Architecture

This document provides an annotated overview of all packages in the Little Boxes game.

## Package Hierarchy

```
little-boxes/
├── main.go                 # Application entry point
├── assets/                 # Sound effects (source files)
├── backend/                # Game server and API
├── frontend/               # TUI client and rendering
│   ├── assets/             # Embedded sound effects
│   └── physics/            # Physics simulation engine
```

## Root Package (`main`)

**Location:** `/`

**Purpose:** Application entry point that initializes and runs the game.

| File | Description |
|------|-------------|
| `main.go` | Entry point; parses flags, initializes backend engine and frontend UI |

## Backend Package (`backend`)

**Location:** `/backend`

**Import:** `github.com/timlinux/little-boxes-go/backend`

**Purpose:** Provides the game server, API endpoints, and core game configuration. Designed for potential networked multiplayer support.

| File | Description |
|------|-------------|
| `types.go` | Core game types and configuration (`GameConfig`, `MovementPattern`, constants) |
| `engine.go` | Game engine orchestration and state management |
| `server.go` | HTTP/WebSocket server for networked play |
| `api.go` | REST API endpoint handlers |

### Key Types
- `GameConfig` - Game settings (viewport size, star counts, spawn rates, energy values)
- `MovementPattern` - Star movement patterns (SineWave, Erratic, Zigzag)

## Frontend Package (`frontend`)

**Location:** `/frontend`

**Import:** `github.com/timlinux/little-boxes-go/frontend`

**Purpose:** Terminal user interface using tcell with braille subcell rendering for smooth graphics. Handles input, rendering, game loop, AI opponent, and audio.

### Core Files

| File | Description |
|------|-------------|
| `types.go` | UI types (`TcellUI` struct, `GameMode`, `UIScreen` constants) |
| `ui_init.go` | UI initialization (`NewTcellUI`, `Run`, `handleResize`, `Close`) |
| `ui_game_loop.go` | Main game loop, update logic, energy mechanics, collision handling |
| `ui_input.go` | Keyboard and mouse input handling for all screens |
| `ui_render.go` | Core rendering with double-buffered braille canvas |

### Screen Renderers

| File | Description |
|------|-------------|
| `ui_screen_menu.go` | Main menu screen with FIGlet title |
| `ui_screen_celebration.go` | Round completion screen with score cards |
| `ui_screen_gameover.go` | Game over screen with final statistics |

### Graphics & Styling

| File | Description |
|------|-------------|
| `braille.go` | Braille subcell canvas with double buffering (2x4 resolution per cell) |
| `styles_tcell.go` | tcell color styles for all UI elements |
| `styles_lipgloss.go` | lipgloss styles (legacy/alternative styling) |

### Audio

| File | Description |
|------|-------------|
| `audio.go` | Audio manager using beep library, embeds and plays OGG sound effects |

#### Sound Effects (embedded in `frontend/assets/`)
| File | Trigger |
|------|---------|
| `gobble.ogg` | Star collected |
| `fill-up.ogg` | Energy filling up |
| `run-down.ogg` | Energy running low |
| `leave_base_whoosh.ogg` | Player leaving home base |
| `arrive_base_chime.ogg` | Player arriving at home base |
| `round_complete.ogg` | Round completed |
| `game_over.ogg` | Game over |

### Game Logic

| File | Description |
|------|-------------|
| `ai_player.go` | AI opponent using behavior trees (`go-behaviortree`) |
| `client.go` | Network client for server communication |
| `model.go` | Bubble Tea model (legacy/alternative UI framework) |

### Key Types
- `TcellUI` - Main UI controller with all game state
- `BrailleCanvas` - Double-buffered subcell rendering canvas
- `AIPlayer` - Behavior tree-based AI opponent
- `AudioManager` - Sound effect playback manager
- `GameMode` - VS Human or VS Computer modes
- `UIScreen` - Menu, Playing, Celebration, GameOver states
- `SoundType` - Enumeration of available sound effects

## Physics Package (`frontend/physics`)

**Location:** `/frontend/physics`

**Import:** `github.com/timlinux/little-boxes-go/frontend/physics`

**Purpose:** Physics simulation using Physix-go library. Manages players, stars, particles, collisions, and world boundaries.

| File | Description |
|------|-------------|
| `types.go` | Core physics types (`World`, `Star`, `Particle`, `HomeBase`, `ParticleType`, info structs) |
| `world.go` | Physics world management (`NewWorld`, `Update`, `Reset`, `InitializePlayers`) |
| `player.go` | Player movement and position (`MovePlayer`, `SetPlayerPosition`, base detection) |
| `star.go` | Star spawning and management (`AddStar`, `RemoveStar`, `GetAllStars`, division) |
| `particle.go` | Explosion particles (`CreateExplosion`, `CreateExplosionWithType`, gravity simulation) |
| `collision.go` | Collision detection (`CheckStarCollision`, `CheckPlayerCollision`, `RepelPlayers`) |

### Key Types
- `World` - Physics world containing all bodies, gravity, and boundaries
- `Star` - Falling star with movement pattern, age, and solid state
- `Particle` - Explosion particle with velocity, life, size, and type
- `ParticleType` - Type of particle (Star, StarSolid, Collision) for coloring
- `HomeBase` - Player home base rectangle
- `StarInfo` / `ParticleInfo` - Rendering information structs

## External Dependencies

| Package | Purpose |
|---------|---------|
| `github.com/gdamore/tcell/v2` | Terminal cell library for TUI rendering |
| `github.com/rudransh61/Physix-go` | 2D physics engine (rigid bodies, vectors) |
| `github.com/joeycumines/go-behaviortree` | Behavior tree library for AI |
| `github.com/gopxl/beep/v2` | Audio playback library |
| `github.com/common-nighthawk/go-figure` | FIGlet ASCII art text |
| `github.com/google/uuid` | UUID generation for star IDs |
| `github.com/charmbracelet/bubbletea` | TUI framework (legacy) |
| `github.com/charmbracelet/lipgloss` | Styling library (legacy) |

## Architecture Notes

### Rendering Pipeline
1. Game loop runs at 30 FPS
2. Physics world updates positions and velocities
3. Braille canvas back buffer is cleared
4. Game elements drawn to back buffer (home bases, stars, particles, players)
5. Buffers swapped, dirty cells detected
6. Only changed cells rendered to tcell screen
7. HUD and border drawn
8. `screen.Show()` syncs to terminal

### Audio System
- Sound files embedded using Go's `embed` package
- Audio manager initializes asynchronously in background
- Uses beep library with OGG/Vorbis decoding
- Non-blocking playback via speaker goroutine

### Energy Mechanics
- Players start with 100% energy
- Energy depletes when off home base (10% per second)
- Collecting stars replenishes energy
- On opponent's empty base: steal 0.1/sec
- On opponent's defended base: lose 0.1/sec to defender
- Player collision (both off base): both lose 0.1, sparks, repulsion

### AI Behavior Tree
```
Selector
├── Sequence: Critical energy (<20%) → Return to base
├── Sequence: Low energy (<35%) + On base + Not rested too long → Stay
├── Sequence: Find nearest star → Move toward it
└── Fallback: Wander randomly
```
