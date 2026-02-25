# Contributing

Thank you for considering contributing to Little Boxes!

## Getting Started

### Prerequisites

- Go 1.21+
- Git
- Node.js 18+ (for web frontend)
- Nix (recommended for reproducible environment)

### Setting Up Development Environment

#### With Nix (Recommended)

```bash
git clone https://github.com/timlinux/little-boxes-go.git
cd little-boxes
nix develop
```

This gives you a complete development environment with all dependencies.

#### Without Nix

```bash
git clone https://github.com/timlinux/little-boxes-go.git
cd little-boxes
go mod download
```

## Development Workflow

### Building

```bash
# Build the binary
make build

# Or with Go directly
go build -o little-boxes .
```

### Running

```bash
# Run the game
make run

# Or directly
./little-boxes
```

### Testing

```bash
# Run all tests
make test

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./backend/...
```

### Code Formatting

```bash
# Format Go code
make fmt

# Or directly
go fmt ./...
```

### Linting

```bash
# Run linter
make lint

# Or with golangci-lint
golangci-lint run
```

## Code Style

### Go Code

- Follow standard Go formatting (gofmt)
- Use meaningful variable and function names
- Add comments for exported functions
- Keep functions focused and small

### Commit Messages

Follow conventional commits:

```
type(scope): description

[optional body]
```

Types:

- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation
- `style`: Formatting, no code change
- `refactor`: Code restructuring
- `test`: Adding tests
- `chore`: Maintenance

Example:

```
feat(ai): add danger avoidance at high difficulty

AI now avoids solid stars that are about to explode
when difficulty is set above 0.3.
```

## Pull Request Process

1. **Fork** the repository
2. **Create a branch** from `main`
3. **Make your changes**
4. **Test** your changes
5. **Format** your code
6. **Commit** with meaningful messages
7. **Push** to your fork
8. **Open a PR** against `main`

### PR Checklist

- [ ] Code follows project style
- [ ] Tests pass locally
- [ ] New features have tests
- [ ] Documentation updated if needed
- [ ] SPECIFICATION.md updated if behaviour changed
- [ ] No breaking changes (or clearly documented)

## Areas for Contribution

### Good First Issues

- Documentation improvements
- Bug fixes
- UI/UX enhancements
- Test coverage

### Feature Ideas

- New star movement patterns
- Additional AI behaviours
- Sound effects
- Accessibility improvements
- Localisation

### Code Quality

- Test coverage improvements
- Performance optimisations
- Code cleanup and refactoring

## Architecture Overview

```
little-boxes/
├── main.go           # Entry point
├── backend/          # Game logic
│   ├── types.go      # Data structures
│   ├── engine.go     # Core game engine
│   └── server.go     # HTTP API
├── frontend/         # Terminal UI
│   ├── tcell_ui.go   # Main UI
│   ├── physics.go    # Physics engine
│   ├── braille.go    # Rendering
│   └── ai_player.go  # AI logic
└── web/              # React frontend
```

See [Architecture](architecture.md) for detailed information.

## Questions?

- Open a GitHub issue
- Check existing issues and PRs
- Review the SPECIFICATION.md

## Code of Conduct

- Be respectful
- Be constructive
- Be patient
- Have fun!
