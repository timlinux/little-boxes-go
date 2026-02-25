# Web Interface

Little Boxes includes a web-based interface built with React.

## Starting the Web Interface

### Method 1: Make Commands

```bash
# Install dependencies first
make web-deps

# Start both backend and frontend
make web-start
```

### Method 2: Manual Start

```bash
# Terminal 1: Start the backend
./little-boxes -web

# Terminal 2: Start the frontend
cd web
npm start
```

Then open http://localhost:3000 in your browser.

## Technology Stack

- **React 18**: Modern React with hooks
- **Chakra UI**: Component library with dark theme
- **Canvas API**: Game rendering
- **Fetch API**: Communication with backend

## Features

### Canvas Rendering

The game area is rendered on an HTML5 canvas:

- Hardware-accelerated graphics
- Smooth animations
- Responsive to window size

### Dark Theme

The entire interface uses a dark colour scheme:

- Easy on the eyes
- Better contrast for game elements
- Consistent with the terminal aesthetic

### Responsive Design

The interface adapts to different screen sizes:

- Desktop: Full game view
- Tablet: Adjusted layout
- Mobile: Touch-friendly controls (planned)

## API Communication

The web frontend communicates with the Go backend via REST API:

```
Browser <--HTTP/JSON--> Go Backend
```

Key endpoints:

| Endpoint | Purpose |
|----------|---------|
| `POST /api/v1/sessions` | Create game session |
| `GET /api/v1/sessions/{id}/state` | Get game state |
| `POST /api/v1/sessions/{id}/move` | Send player movement |
| `POST /api/v1/sessions/{id}/position` | Set player position |

## Controls

### Keyboard

Same as the terminal interface:

- **Player 1**: WASD
- **Player 2**: Arrow keys

### Mouse (Planned)

- Click to move Player 1
- Touch support for mobile devices

## Development

### Project Structure

```
web/
├── public/
│   └── index.html
├── src/
│   ├── App.jsx
│   ├── api.js
│   ├── components/
│   │   ├── Game.jsx
│   │   ├── Menu.jsx
│   │   └── ...
│   └── index.js
└── package.json
```

### Building for Production

```bash
cd web
npm run build
```

This creates an optimised production build in `web/build/`.

### Running Tests

```bash
cd web
npm test
```

## Limitations

The web interface currently has some limitations compared to the terminal:

- No braille rendering (uses standard canvas graphics)
- Single-player focus (networking planned)
- Some visual effects simplified

## Future Plans

- WebSocket support for real-time multiplayer
- Progressive Web App (PWA) support
- Touch controls for mobile
- Leaderboards
