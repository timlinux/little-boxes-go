# Architecture

Little Boxes follows a clean separation between game logic, rendering, and user interface.

## High-Level Overview

```
┌─────────────────────────────────────────────────────────────┐
│                      User Interfaces                        │
├───────────────────────┬─────────────────────────────────────┤
│   Terminal (tcell)    │         Web (React)                 │
│   ┌─────────────┐     │     ┌──────────────┐               │
│   │ TcellUI     │     │     │ React App    │               │
│   │ + Braille   │     │     │ + Canvas     │               │
│   │ + Physics   │     │     │ + Chakra UI  │               │
│   └──────┬──────┘     │     └──────┬───────┘               │
└──────────┼────────────┴────────────┼────────────────────────┘
           │                         │
           │ Direct                  │ HTTP/JSON
           │                         │
┌──────────▼─────────────────────────▼────────────────────────┐
│                      Backend Layer                          │
│   ┌─────────────┐     ┌─────────────┐     ┌─────────────┐  │
│   │   Engine    │◄───►│   Server    │◄───►│   Client    │  │
│   │  (Game      │     │  (REST API) │     │  (HTTP)     │  │
│   │   Logic)    │     │             │     │             │  │
│   └──────┬──────┘     └─────────────┘     └─────────────┘  │
│          │                                                  │
│   ┌──────▼──────┐                                          │
│   │   Types     │                                          │
│   │ (Structures)│                                          │
│   └─────────────┘                                          │
└─────────────────────────────────────────────────────────────┘
```

## Package Structure

### `main.go`

Entry point handling:

- Command-line flag parsing
- Run mode selection (combined, server, client, web)
- Signal handling for graceful shutdown

### `backend/`

Core game logic independent of rendering.

#### `types.go`

Data structures:

```go
type Star struct {
    ID       string
    X, Y     float64
    VX, VY   float64
    Radius   float64
    IsSolid  bool
    Age      float64
    Pattern  MovementPattern
}

type Player struct {
    ID         int
    X, Y       float64
    Score      int
    Energy     float64
    OnHomeBase bool
}

type GameState struct {
    Phase        GamePhase
    Round        int
    Players      [2]Player
    Stars        []Star
    // ...
}
```

#### `engine.go`

Game logic:

- Star spawning and lifecycle
- Collision detection
- Scoring
- Round management
- Statistics tracking

#### `server.go`

HTTP REST API:

- Session management
- State queries
- Player input handling
- CORS support for web clients

### `frontend/`

Terminal user interface components.

#### `tcell_ui.go`

Main UI controller:

- Screen initialisation
- Event loop
- Screen switching (menu, game, celebration, game over)
- Input handling

#### `physics.go`

Physix-go integration:

- Physics world setup
- Star bodies with movement patterns
- Particle system
- Player movement physics

#### `braille.go`

Braille rendering canvas:

- Subcell pixel setting/clearing
- Shape primitives (lines, circles, rectangles)
- Star shapes
- Bitmap font rendering
- Double buffering

#### `ai_player.go`

AI opponent:

- Behaviour tree implementation
- Decision priorities
- Target selection
- Movement calculation

#### `ui_render.go`

Game rendering:

- Canvas composition
- Colour assignment
- HUD rendering
- Screen-specific renders

#### `styles_tcell.go`

Visual styles:

- Colour definitions
- Style presets for different elements

### `web/`

React web frontend.

#### `src/App.jsx`

Main application component:

- Routing
- State management
- API integration

#### `src/api.js`

API client:

- Session creation
- State polling
- Input sending

#### `src/components/`

React components:

- Game canvas
- Menu screens
- HUD elements

## Data Flow

### Game Loop (Terminal)

```
┌─────────────────────────────────────────────────┐
│                   Game Loop                     │
│                                                 │
│  ┌──────────┐    ┌──────────┐    ┌──────────┐ │
│  │  Input   │───►│  Update  │───►│  Render  │ │
│  │  Events  │    │  State   │    │  Screen  │ │
│  └──────────┘    └──────────┘    └──────────┘ │
│       │               │               │        │
│       │               │               │        │
│  ┌────▼────┐    ┌────▼────┐    ┌────▼────┐   │
│  │ Player  │    │ Physics │    │ Braille │   │
│  │ Movement│    │ Engine  │    │ Canvas  │   │
│  └─────────┘    └─────────┘    └─────────┘   │
│                                               │
│  Target: 30 FPS (33ms per frame)             │
└───────────────────────────────────────────────┘
```

### API Data Flow (Web)

```
Browser                    Server
   │                          │
   │  POST /sessions          │
   │─────────────────────────►│
   │  {session_id}            │
   │◄─────────────────────────│
   │                          │
   │  POST /sessions/{id}/start
   │─────────────────────────►│
   │  {game_state}            │
   │◄─────────────────────────│
   │                          │
   │  GET /sessions/{id}/state (polling)
   │─────────────────────────►│
   │  {game_state}            │
   │◄─────────────────────────│
   │                          │
   │  POST /sessions/{id}/move
   │─────────────────────────►│
   │  {ack}                   │
   │◄─────────────────────────│
```

## Key Design Decisions

### Braille Rendering

Using Unicode braille characters provides 8x the resolution of standard characters without requiring graphics mode.

### Physics Engine

Physix-go provides realistic movement and collision without the overhead of a full game engine.

### Behaviour Trees

The AI uses behaviour trees instead of state machines because:

- Easier to add new behaviours
- Clear priority ordering
- Composable actions

### REST API

Stateless REST API allows:

- Multiple simultaneous games
- Easy web integration
- Future mobile support

### Double Buffering

Prevents screen tearing by:

1. Drawing to off-screen buffer
2. Computing differences
3. Updating only changed cells

## Performance Considerations

### Terminal Rendering

- Only update changed cells
- Cache computed braille characters
- Batch screen updates

### Physics

- Fixed timestep (33ms)
- Spatial partitioning for collisions
- Pool particle objects

### Memory

- Reuse star objects
- Limit particle count
- Clear expired entities promptly

## Extension Points

### Adding New Star Patterns

1. Add pattern constant to `types.go`
2. Implement movement in `physics.go`
3. Add to random selection

### Adding New AI Behaviours

1. Implement `behaviortree.Node`
2. Add to behaviour tree in `ai_player.go`
3. Adjust priorities as needed

### Adding New Visual Effects

1. Implement drawing in `braille.go`
2. Call from render functions
3. Add colour style if needed
