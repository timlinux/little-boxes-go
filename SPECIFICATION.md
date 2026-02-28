# Little Boxes - Specification

## Overview

Little Boxes is a multiplayer competitive star-collecting game. Two players compete to collect falling stars while managing their home base health. The game features progressive difficulty with each round.

## User Stories

### US-001: Start a New Game
**As a** player
**I want to** start a new game from the main menu
**So that** I can begin playing against another player or the computer

**Acceptance Criteria:**
- Menu displays "Play vs Human" option for two-player mode
- Menu displays "Play vs Computer" option for single-player mode
- Selecting either option initializes game state
- Both players begin at their respective home bases
- Round 1 begins with stars spawning

### US-002: Control Player Movement
**As a** player
**I want to** move my character around the game area
**So that** I can collect stars and avoid explosions

**Acceptance Criteria:**
- Player 1 uses WASD keys or mouse for movement
- Player 2 uses Arrow keys for movement (in vs Human mode)
- Player 2 is controlled by AI (in vs Computer mode)
- Movement is smooth and responsive
- Players cannot move outside the viewport

### US-009: Play Against AI Opponent
**As a** player
**I want to** play against a computer-controlled opponent
**So that** I can enjoy the game solo without needing a second human player

**Acceptance Criteria:**
- Select "Play vs Computer" from main menu
- AI controls Player 2 using behavior tree decision making
- AI prioritizes returning to base when energy is critical (<20%)
- AI stays on base briefly when energy is low (<40%) and on base
- AI chases nearest collectible star
- AI avoids solid stars (which are about to explode) at higher difficulty
- AI has configurable difficulty (affects reaction time and movement precision)
- AI wanders randomly when no other actions are applicable

### US-003: Collect Stars
**As a** player
**I want to** collect falling stars by touching them
**So that** I can score points and restore my base health

**Acceptance Criteria:**
- Stars can only be collected when player is NOT on home base
- Collision detection triggers star collection
- Points are awarded based on distance from home base (1-5 points)
- Base health is restored by a configurable amount per star
- Star disappears upon collection

### US-004: Manage Base Health
**As a** player
**I want to** see my base health depleting when I'm away
**So that** I can make strategic decisions about star collection

**Acceptance Criteria:**
- Health bar displays current health (0-100%)
- Health depletes when player is away from home base
- Depletion rate increases each round
- Health restores when collecting stars
- Game ends when health reaches 0%

### US-005: Survive Star Explosions
**As a** player
**I want to** avoid damage from star explosions
**So that** I can maintain my base health

**Acceptance Criteria:**
- Stars explode after 10 seconds of existence
- Explosion creates damage radius
- Players on home base are immune to explosion damage
- Damage scales with distance from explosion center

### US-006: Complete Rounds
**As a** player
**I want to** complete rounds by collecting all stars
**So that** I can progress to more challenging rounds

**Acceptance Criteria:**
- Round completes when all stars are collected
- Celebration screen displays between rounds
- Both players' scores are shown
- "Next Round" button advances to next round
- Difficulty increases (faster spawn rate)

### US-007: Win the Game
**As a** player
**I want to** win by depleting my opponent's base
**So that** I can achieve victory

**Acceptance Criteria:**
- Game ends when any player's base health reaches 0
- Surviving player receives 5 bonus points
- Winner is announced on game over screen
- Option to return to main menu

### US-008: View Statistics
**As a** player
**I want to** see game statistics
**So that** I can track my performance over time

**Acceptance Criteria:**
- Total stars collected per player
- Total score per player
- Games played
- Wins per player
- High scores
- Statistics persist between sessions

## Business Rules

### BR-001: Star Spawning
- Stars spawn at the top of the screen
- Initial spawn rate: 2.0 seconds between spawns
- Minimum spawn rate: 0.3 seconds
- Spawn rate decreases by 0.05 seconds per star spawned
- 30 stars per round (configurable)

### BR-002: Star Lifetime
- 0-5 seconds: Star displays as outline
- 5-10 seconds: Star displays as solid
- After 10 seconds: Star explodes

### BR-003: Star Movement Patterns
Stars have one of three movement patterns:
1. **Sine Wave**: Oscillates perpendicular to travel direction
2. **Erratic**: 10% chance per frame to change direction
3. **Zigzag**: Periodic direction reversals

Stars bounce off screen edges and may change pattern on collision.

### BR-004: Star Pulsing
- Stars pulse in scale from 0.7x to 1.3x base size
- Pulse period is random per star (0.5-2.0 seconds)
- Creates visual variety and collection challenge

### BR-005: Distance-Based Scoring
- Points awarded: 1 + 4 * (distance / max_distance)
- Maximum points (5) for collecting at farthest point
- Minimum points (1) for collecting near home base
- Encourages risk-taking gameplay

### BR-006: Base Depletion
- Energy depletes every 100ms tick when off home base
- Depletion amount: 0.01 (1%) per tick = 10% per second (10 seconds to drain)
- Rate multiplied by round number each round
- Only depletes when player is off home base
- Star collection restores 0.1 health (configurable)
- On home base: slow regeneration at 0.02 health/second
- Energy timer resets when returning to home base

### BR-007: Player Scaling
- Score 0-20: Player grows larger (up to 2x)
- Score 20+: Player shrinks (minimum 0.5x)
- Visual feedback for score progression

### BR-008: Round Progression
Each new round:
- Resets star count to 0
- Clears remaining stars
- Increases base depletion rate
- Decreases spawn intervals
- Returns players to home bases

### BR-009: Game Over Conditions
Game ends when:
- Both players' bases are depleted (draw)
- One player's base is depleted (other player wins)
- Surviving player receives 5 bonus points

### BR-010: Home Base Safety
- Players on home base:
  - Cannot collect stars
  - Do not lose base health
  - Are immune to explosion damage
  - Display with square corners
- Players off home base:
  - Can collect stars
  - Lose base health over time
  - Take explosion damage
  - Display with rounded corners

### BR-015: Energy Stealing
- When a player enters the opponent's home base:
  - They steal 0.1 energy per second from the opponent
  - The stolen energy is added to the attacker's energy (capped at 1.0)
  - Only steals if opponent has energy remaining
  - This creates an aggressive offensive strategy option

### BR-011: Star Collection Explosions
- When a player collides with a star:
  - Collision requires precise subpixel overlap (sampled at 16 points around player circle)
  - Star explodes into particles (15 particles per explosion)
  - Explosion particles have gravity applied (fall downward)
  - Particles bounce off walls and floor with energy loss
  - Particles fade over 0.5-2.0 seconds
- Visual feedback: particles rendered in orange

### BR-012: Star Division
- When an explosion particle collides with another star:
  - The star divides into two smaller stars (each half the original radius)
  - New stars inherit parent star's age and solid state
  - New stars move in opposite horizontal directions
  - Stars smaller than radius 2 do not divide (they disappear)
  - Divided stars continue normal movement patterns

### BR-013: Particle Physics
- Particles are subject to gravity (100 units/second²)
- Particles bounce off walls with 60% velocity retention
- Particles bounce off floor with 50% velocity retention and friction
- Particle life: 0.5 to 2.0 seconds
- Particle size: 1 to 3 units

### BR-014: AI Opponent Behavior
The AI opponent uses a behavior tree with the following priority-ordered behaviors:
1. **Critical Energy Recovery**: When energy < 20%, return to home base immediately
2. **Low Energy Rest**: When energy < 35% and already on base, rest briefly (1.5-2.5 seconds max)
3. **Star Collection**: Chase the nearest collectible star
4. **Wander**: Random movement when no other actions are applicable

AI characteristics:
- Reaction time: 0.1s (hard) to 0.3s (easy) between decisions
- Movement imprecision: Higher at lower difficulty (random offset added to direction)
- Star prediction: At higher difficulty, AI leads moving stars
- Danger avoidance: At difficulty > 0.3, AI avoids solid stars that are about to explode
- Default difficulty: 0.7 (medium-hard)
- Rest timer resets when AI leaves base, preventing getting stuck
- Rest duration randomized each time for natural behavior variety

## Functional Requirements

### FR-001: Multiple Run Modes
The application supports three run modes:
1. **Combined Mode** (default): Server + TUI in single process
2. **Server Mode** (`-server`): HTTP API server only
3. **Client Mode** (`-client`): TUI client connecting to remote server
4. **Web Mode** (`-web`): HTTP API server for web frontend

### FR-002: REST API Endpoints
Base path: `/api/v1`

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check |
| `/sessions` | POST | Create session |
| `/sessions` | GET | List sessions |
| `/sessions/{id}` | DELETE | Delete session |
| `/sessions/{id}/start` | POST | Start game |
| `/sessions/{id}/round` | POST | Start new round |
| `/sessions/{id}/reset` | POST | Reset game |
| `/sessions/{id}/move` | POST | Move player |
| `/sessions/{id}/position` | POST | Set player position |
| `/sessions/{id}/state` | GET | Get game state |
| `/sessions/{id}/config` | GET | Get configuration |
| `/sessions/{id}/stats` | GET | Get statistics |
| `/sessions/{id}/stats/save` | POST | Save statistics |
| `/sessions/{id}/update` | POST | Trigger game update |

### FR-003: Session Management
- Unique 32-character hex session IDs
- Session-scoped game instances
- Multiple concurrent sessions supported
- Session tracks creation time and last activity

### FR-004: TUI Interface
- Built with tcell for terminal rendering
- Physix-go physics engine for realistic star movement
- Braille subcell rendering (2x4 resolution per terminal cell)
- Beautiful ASCII art screens with decorative elements
- Main menu with game mode selection:
  - "Play vs Human" for two-player local multiplayer
  - "Play vs Computer" for single-player vs AI
  - "Quit" to exit the game
- Keyboard navigation (arrow keys, j/k) and click support for menus
- Real-time game rendering at 30 FPS
- Health bars for both players
- Score display with player score cards
- Round and star count
- Help text with controls (shows "P2: AI" in vs Computer mode)
- Mouse support for Player 1 movement
- Left-click support on all screens (menu, celebration, game over)
- Unicode character rendering (stars, players, borders, braille patterns)
- Particle effects with gravity for star explosions
- Celebration screen with VS display and score comparison
- Game Over screen with ASCII art banner, winner trophy, and final statistics

### FR-005: Web Interface
- React-based SPA
- Chakra UI components
- Canvas-based game rendering
- Responsive layout
- Dark theme
- Animated transitions

### FR-006: Statistics Persistence
- JSON file storage
- Location: `~/.config/little-boxes/stats.json`
- Auto-created on first save
- Loaded on session creation
- Saved on session end

## Technical Architecture

### Backend Package (`backend/`)
- `types.go`: Game types (Star, Player, GameState, etc.)
- `api.go`: GameAPI interface definition
- `engine.go`: Game engine implementation
- `server.go`: HTTP REST API server

### Frontend Package (`frontend/`)
- `tcell_ui.go`: tcell-based terminal UI with game mode selection
- `physics.go`: Physix-go physics integration with particles and collision detection
- `braille.go`: Braille subcell rendering canvas (2x4 dots per terminal cell)
- `ai_player.go`: AI opponent using go-behaviortree for decision making
- `styles.go`: Lipgloss styles (legacy)
- `model.go`: Bubble Tea model (legacy)
- `client.go`: HTTP API client

### Web Package (`web/`)
- React 18 with hooks
- Chakra UI 2.x
- Framer Motion animations
- Canvas-based game rendering

## Configuration

### Default Game Configuration
```go
ViewportWidth:       800
ViewportHeight:      600
StarsPerRound:       30
InitialSpawnRate:    2.0  // seconds
MinSpawnRate:        0.3  // seconds
SpawnRateDecrement:  0.05 // seconds
BaseDepletionRate:   0.03 // health/second
StarCollectionValue: 0.1  // health restored
PlayerSize:          40   // pixels
StarSize:            20   // pixels
HomeBaseWidth:       100  // pixels
HomeBaseHeight:      80   // pixels
```

### Command-Line Flags
```
-server     Run in server-only mode
-client     Run in client-only mode
-web        Run server for web frontend
-port       API server port (default: 8765)
-host       Server host for client mode (default: localhost)
-version    Show version and exit
```

## Version History

### v1.0.0
- Initial release
- Two-player local multiplayer
- TUI frontend using tcell and Physix-go physics engine
- Web frontend using React + Chakra UI
- REST API backend with session management
- Statistics tracking and persistence

## Branding Requirements

### BR-016: Kartoza Branding
The following branding footer must appear throughout the application and documentation:

**Format:** "Made with 💗 by Kartoza | Donate! | GitHub"

**Required Locations:**
1. **README.md** - At the bottom of the file
2. **TUI Main Menu** - At the bottom of the menu screen
3. **mkdocs Landing Page** (docs/index.md) - At the bottom of the page
4. **mkdocs Footer** - On all documentation pages via mkdocs.yml copyright
5. **Settings Panel** - At the bottom (if/when a settings panel is implemented)

**Link Targets:**
- "Kartoza" links to: https://kartoza.com
- "Donate!" links to: https://github.com/sponsors/timlinux
- "GitHub" links to: https://github.com/timlinux/little-boxes-go

**TUI Keyboard Shortcuts (Main Menu):**
- `K` - Opens Kartoza website in default browser
- `D` - Opens GitHub Sponsors donation page in default browser
- `G` - Opens GitHub repository in default browser
