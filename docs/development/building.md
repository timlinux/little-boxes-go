# Building

Guide to building Little Boxes from source.

## Prerequisites

### Required

- **Go 1.21+**: The Go programming language
- **Git**: For cloning the repository

### Optional

- **Nix**: For reproducible builds
- **Node.js 18+**: For web frontend development
- **Make**: For build automation

## Getting the Source

```bash
git clone https://github.com/timlinux/little-boxes-go.git
cd little-boxes
```

## Building with Nix (Recommended)

Nix provides a reproducible build environment with all dependencies.

### Enter Development Shell

```bash
nix develop
```

This gives you:

- Go compiler
- Node.js and npm
- Development tools
- Correct environment variables

### Build

```bash
# Inside nix develop shell
go build -o little-boxes .
```

### Run

```bash
./little-boxes
```

## Building with Go

If you don't use Nix, you can build directly with Go.

### Install Dependencies

```bash
go mod download
```

### Build

```bash
go build -o little-boxes .
```

### Build with Version Info

```bash
go build -ldflags "-X main.version=1.0.0" -o little-boxes .
```

## Using the Makefile

The Makefile provides convenient shortcuts.

### Available Targets

| Target | Description |
|--------|-------------|
| `make` | Build and run |
| `make build` | Build binary |
| `make run` | Run the game |
| `make test` | Run tests |
| `make fmt` | Format code |
| `make lint` | Run linter |
| `make clean` | Remove build artifacts |
| `make web-deps` | Install web dependencies |
| `make web-start` | Start web dev server |

### Build

```bash
make build
```

### Run Tests

```bash
make test
```

### Format Code

```bash
make fmt
```

## Cross-Compilation

Go makes cross-compilation straightforward.

### Linux AMD64

```bash
GOOS=linux GOARCH=amd64 go build -o little-boxes-linux-amd64 .
```

### macOS AMD64

```bash
GOOS=darwin GOARCH=amd64 go build -o little-boxes-darwin-amd64 .
```

### macOS ARM64 (Apple Silicon)

```bash
GOOS=darwin GOARCH=arm64 go build -o little-boxes-darwin-arm64 .
```

### Windows AMD64

```bash
GOOS=windows GOARCH=amd64 go build -o little-boxes-windows-amd64.exe .
```

## Building the Web Frontend

### Install Dependencies

```bash
cd web
npm install
```

### Development Build

```bash
npm start
```

Opens development server at http://localhost:3000

### Production Build

```bash
npm run build
```

Creates optimised build in `web/build/`.

## Build Verification

### Run Tests

```bash
go test ./...
```

### Run with Verbose Output

```bash
go test -v ./...
```

### Run with Coverage

```bash
go test -cover ./...
```

### Generate Coverage Report

```bash
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

## Build Configuration

### Go Module

The `go.mod` file defines the module and dependencies:

```go
module github.com/timlinux/little-boxes-go

go 1.21

require (
    github.com/gdamore/tcell/v2 v2.7.4
    github.com/rudransh61/Physix-go v1.2.0
    github.com/joeycumines/go-behaviortree v1.11.0
    // ...
)
```

### Nix Flake

The `flake.nix` defines the Nix build:

```nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { self, nixpkgs, flake-utils }:
    flake-utils.lib.eachDefaultSystem (system:
      let pkgs = nixpkgs.legacyPackages.${system};
      in {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            nodejs
            # ...
          ];
        };

        packages.default = pkgs.buildGoModule {
          pname = "little-boxes";
          version = "1.0.0";
          src = ./.;
          vendorHash = "...";
        };
      });
}
```

## Troubleshooting

### Missing Dependencies

```bash
# Update Go module dependencies
go mod tidy
```

### CGO Issues

Little Boxes uses pure Go and shouldn't need CGO:

```bash
CGO_ENABLED=0 go build -o little-boxes .
```

### Build Cache Issues

```bash
# Clear build cache
go clean -cache

# Rebuild
go build -o little-boxes .
```

### Web Build Issues

```bash
# Clear npm cache
cd web
rm -rf node_modules
npm cache clean --force
npm install
```

## Continuous Integration

The project uses GitHub Actions for CI.

### Build Workflow

```yaml
name: Build
on: [push, pull_request]
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.21'
      - run: go build -v ./...
      - run: go test -v ./...
```

### Release Workflow

Releases are built automatically when a tag is pushed:

```bash
git tag v1.0.0
git push origin v1.0.0
```
