<p align="center">
  <img src="docs/assets/images/menu.png" alt="Little Boxes Menu" width="600">
</p>

<h1 align="center">Little Boxes</h1>

<p align="center">
  <strong>A competitive star-collecting game for two players</strong>
</p>

<p align="center">
  <a href="https://github.com/timlinux/little-boxes-go/actions/workflows/build.yml"><img src="https://github.com/timlinux/little-boxes-go/actions/workflows/build.yml/badge.svg" alt="Build Status"></a>
  <a href="https://github.com/timlinux/little-boxes-go/releases/latest"><img src="https://img.shields.io/github/v/release/timlinux/little-boxes-go?color=blue" alt="Latest Release"></a>
  <a href="https://github.com/timlinux/little-boxes-go/blob/main/LICENSE"><img src="https://img.shields.io/github/license/timlinux/little-boxes-go" alt="License"></a>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white" alt="Go Version">
  <img src="https://img.shields.io/badge/React-18-61DAFB?logo=react&logoColor=white" alt="React">
  <img src="https://img.shields.io/badge/Platform-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey" alt="Platform">
</p>

<p align="center">
  <a href="#features">Features</a> •
  <a href="#screenshots">Screenshots</a> •
  <a href="#installation">Installation</a> •
  <a href="#how-to-play">How to Play</a> •
  <a href="#game-mechanics">Game Mechanics</a> •
  <a href="#support-little-boxes">Support</a>
</p>

---

<div align="center">

### **Love Little Boxes? Support its development!**

Little Boxes is **free and open source**, built with love during nights and weekends.
Your support keeps the project alive and growing!

<a href="https://github.com/sponsors/timlinux">
  <img src="https://img.shields.io/badge/Sponsor-%E2%9D%A4-ea4aaa?style=for-the-badge&logo=github-sponsors" alt="Sponsor on GitHub">
</a>
<a href="https://ko-fi.com/timlinux">
  <img src="https://img.shields.io/badge/Ko--fi-Support-%23FF5E5B?style=for-the-badge&logo=ko-fi&logoColor=white" alt="Support on Ko-fi">
</a>
<a href="https://kartoza.com/donate">
  <img src="https://img.shields.io/badge/Stripe-Donate-%23635BFF?style=for-the-badge&logo=stripe&logoColor=white" alt="Donate via Stripe">
</a>

**Suggested donation: €10 / $10** - *Less than a coffee a month, helps a developer for a day!*

</div>

---

Little Boxes is a fast-paced, physics-driven arcade game where two players compete to collect falling stars while defending their home bases. Built with Go, it features stunning braille-based graphics in the terminal, realistic physics with particle effects, and an intelligent AI opponent.

## Features

- **Beautiful Terminal Graphics**
  - High-resolution braille subcell rendering (2x4 dots per character)
  - Smooth 30 FPS animations with double buffering
  - Particle effects with physics simulation
  - FIGlet ASCII art titles and bitmap number displays

- **Engaging Gameplay**
  - Two-player local multiplayer or vs AI
  - Progressive difficulty with faster star spawning each round
  - Distance-based scoring rewards risk-taking
  - Energy management creates strategic depth

- **Smart AI Opponent**
  - Behavior tree-driven decision making
  - Configurable difficulty levels
  - Prioritises survival when energy is critical
  - Avoids dangerous stars about to explode

- **Physics Engine**
  - Stars with sine wave, erratic, and zigzag movement patterns
  - Pulsing star animations
  - Explosion particles with gravity and wall bouncing
  - Star division when particles collide

- **Cross-Platform**
  - Native binaries for Linux, macOS, and Windows
  - Reproducible builds with Nix flakes
  - Web interface with React + Chakra UI

## Screenshots

### Main Menu

<p align="center">
  <img src="docs/assets/images/menu.png" alt="Main Menu" width="700">
  <br>
  <em>Beautiful braille-rendered title with animated stars</em>
</p>

### Gameplay

<p align="center">
  <img src="docs/assets/images/gameplay.png" alt="Gameplay" width="700">
  <br>
  <em>Two players competing to collect stars while managing base energy</em>
</p>

### Game Over

<p align="center">
  <img src="docs/assets/images/gameover.png" alt="Game Over Screen" width="700">
  <br>
  <em>Victory screen with braille graphics and final statistics</em>
</p>

## Installation

### Pre-built Binaries

Download the latest release for your platform from the [Releases](https://github.com/timlinux/little-boxes-go/releases) page:

| Platform | Package |
|----------|---------|
| Linux | `little-boxes-linux-amd64` |
| macOS | `little-boxes-darwin-amd64`, `little-boxes-darwin-arm64` |
| Windows | `little-boxes-windows-amd64.exe` |

### Using Nix Flakes

```bash
# Run directly
nix run github:timlinux/little-boxes-go

# Or install to your profile
nix profile install github:timlinux/little-boxes-go

# Enter development shell
nix develop
```

### From Source

```bash
git clone https://github.com/timlinux/little-boxes-go.git
cd little-boxes
go build -o little-boxes .
./little-boxes
```

## How to Play

### Controls

| Player 1 | Player 2 | Action |
|----------|----------|--------|
| W / Mouse | ↑ | Move Up |
| S | ↓ | Move Down |
| A | ← | Move Left |
| D | → | Move Right |

**Menu Navigation:** Arrow keys, Enter or Click to select

**ESC** - Return to menu | **Q** - Quit game

**Footer Links:** **K** - Kartoza | **D** - Donate | **G** - GitHub

### Game Modes

- **Play vs Human**: Two-player local multiplayer on the same keyboard
- **Play vs Computer**: Single-player against AI opponent

### Objective

1. **Collect Stars** - Move your player orb to touch falling stars
2. **Score Points** - Stars are worth 1-5 points based on distance from your home base
3. **Manage Energy** - Your base energy depletes when you're away from home
4. **Collect Stars for Energy** - Gathering stars while off-base restores energy
5. **Defend Your Base** - Return home to stop energy drain and regenerate
6. **Win** - Deplete your opponent's energy to zero!

## Game Mechanics

### Star Behaviour

| Phase | Time | Appearance | Behaviour |
|-------|------|------------|-----------|
| Normal | 0-5s | Outline star | Safe to collect |
| Solid | 5-10s | Filled star | Worth more points, about to explode |
| Explosion | >10s | Particle burst | Damages nearby players |

### Scoring System

- **Distance Bonus**: 1-5 points per star based on distance from home base
- **Risk/Reward**: Farther stars = more points but more energy drain
- **Victory Bonus**: +5 points for depleting opponent's base

### Energy System

- **Off Base**: Energy drains at increasing rate each round
- **On Base**: Slow regeneration, but cannot collect stars
- **Star Collection**: Restores 10% energy per star (only when off base)
- **Energy Stealing**: Enter opponent's base to steal their energy!

### Star Movement Patterns

- **Sine Wave**: Smooth oscillating motion
- **Erratic**: Random direction changes
- **Zigzag**: Periodic sharp direction reversals

## Development

### Prerequisites

- Go 1.21+
- Node.js 18+ (for web frontend)
- Nix (optional, for reproducible builds)

### Building

```bash
# Enter development shell (with Nix)
nix develop

# Build binary
make build

# Run directly
make run

# Run tests
make test

# Format code
make fmt
```

### Web Frontend

```bash
# Install dependencies
make web-deps

# Start development server
make web-start
```

Then open http://localhost:3000 in your browser.

### Project Structure

```
little-boxes/
├── main.go              # Entry point with run modes
├── backend/             # Game engine and REST API
│   ├── types.go         # Game types (Star, Player, etc.)
│   ├── engine.go        # Core game logic
│   └── server.go        # HTTP REST API
├── frontend/            # Terminal UI
│   ├── tcell_ui.go      # Main TUI implementation
│   ├── physics.go       # Physix-go integration
│   ├── braille.go       # Braille canvas rendering
│   ├── ai_player.go     # AI opponent behaviour tree
│   └── ui_render.go     # Game rendering
├── web/                 # React web frontend
├── assets/              # Audio files (OGG)
├── flake.nix            # Nix flake for reproducible builds
└── SPECIFICATION.md     # Full game specification
```

## Technology

- **Backend**: Go with REST API architecture
- **TUI**: [tcell](https://github.com/gdamore/tcell) for terminal rendering
- **Physics**: [Physix-go](https://github.com/rudransh61/Physix-go) for game physics
- **AI**: [go-behaviortree](https://github.com/joeycumines/go-behaviortree) for AI decisions
- **Audio**: [Beep](https://github.com/gopxl/beep) for sound effects
- **Web**: React 18 + [Chakra UI](https://chakra-ui.com/)
- **ASCII Art**: [go-figure](https://github.com/common-nighthawk/go-figure) for FIGlet text

## Acknowledgements

- Built with excellent open source libraries
- Inspired by classic arcade games
- Braille rendering technique for high-resolution terminal graphics

## Support Little Boxes

<div align="center">

### **Little Boxes brightened your day? Return the favour!**

This project represents **many hours** of development, testing, and refinement.
If Little Boxes has given you joy, consider supporting its creator.

| What Your Support Provides | |
|---|---|
| Ongoing maintenance & bug fixes | |
| New features & game modes | |
| Better AI opponents | |
| Coffee to fuel late-night coding | |

<br>

<a href="https://github.com/sponsors/timlinux">
  <img src="https://img.shields.io/badge/GitHub_Sponsors-%E2%9D%A4_Become_a_Sponsor-ea4aaa?style=for-the-badge&logo=github-sponsors" alt="Sponsor on GitHub">
</a>

<br><br>

<a href="https://ko-fi.com/timlinux">
  <img src="https://img.shields.io/badge/Ko--fi-Buy_me_a_coffee-%23FF5E5B?style=for-the-badge&logo=ko-fi&logoColor=white" alt="Support on Ko-fi">
</a>
&nbsp;&nbsp;
<a href="https://kartoza.com/donate">
  <img src="https://img.shields.io/badge/Stripe_(Kartoza)-Donate-%23635BFF?style=for-the-badge&logo=stripe&logoColor=white" alt="Donate via Stripe">
</a>

<br><br>

### **Suggested: €10 / $10**

*That's less than two coffees - but it makes a real difference!*

Every contribution, no matter how small, is deeply appreciated and helps keep Little Boxes free for everyone.

**Thank you for being awesome!**

</div>

---

## License

MIT License - see [LICENSE](LICENSE) for details.

---

<p align="center">
  Made with 💗 by <a href="https://kartoza.com">Kartoza</a> |
  <a href="https://github.com/sponsors/timlinux">Donate!</a> |
  <a href="https://github.com/timlinux/little-boxes-go">GitHub</a>
</p>
