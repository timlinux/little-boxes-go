# Changelog

All notable changes to Little Boxes will be documented here.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Planned

- WebSocket support for real-time multiplayer
- Mobile touch controls
- Leaderboards
- Additional AI personalities

## [1.0.0] - 2024-02-25

### Added

- **Terminal Interface**
    - Braille subcell rendering for high-resolution graphics
    - Double buffering for flicker-free animation
    - 30 FPS game loop
    - Mouse support for Player 1
    - Keyboard navigation (WASD, Arrow keys)

- **Gameplay**
    - Two-player local multiplayer
    - AI opponent with behaviour tree
    - 30 stars per round
    - Distance-based scoring (1-5 points)
    - Energy management system
    - Energy stealing mechanic

- **Star System**
    - Three movement patterns (sine wave, erratic, zigzag)
    - Pulsing animation
    - Two-phase lifecycle (outline, solid)
    - Explosion after 10 seconds
    - Particle effects with physics
    - Star division on particle collision

- **AI Opponent**
    - Behaviour tree decision making
    - Priority-based actions
    - Configurable difficulty
    - Danger avoidance at high difficulty

- **Visual Effects**
    - FIGlet ASCII art titles
    - Bitmap number rendering
    - Particle explosions with gravity
    - Coloured energy bars
    - Dynamic base colouring

- **Audio**
    - Sound effects for star collection
    - Explosion sounds
    - Menu navigation sounds

- **Screens**
    - Main menu with braille graphics
    - Gameplay screen with HUD
    - Celebration screen between rounds
    - Game over screen with statistics

- **Web Interface**
    - React 18 frontend
    - Chakra UI components
    - Canvas-based rendering
    - REST API integration

- **Backend**
    - REST API with session management
    - Multiple run modes (combined, server, client, web)
    - Statistics persistence
    - CORS support

- **Build System**
    - Nix flake for reproducible builds
    - Makefile for common tasks
    - Cross-platform support (Linux, macOS, Windows)

### Technical

- Built with Go 1.21+
- tcell for terminal rendering
- Physix-go for physics simulation
- go-behaviortree for AI
- Beep for audio playback
- go-figure for FIGlet text

---

## Version History Notes

### Versioning Scheme

- **MAJOR**: Breaking changes to gameplay or API
- **MINOR**: New features, game modes, or significant enhancements
- **PATCH**: Bug fixes and minor improvements

### Support Policy

- Latest version: Full support
- Previous major version: Security fixes only
- Older versions: No support

### Reporting Issues

Found a bug or have a suggestion? Please open an issue on [GitHub](https://github.com/timlinux/little-boxes-go/issues).
