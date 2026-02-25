# Installation

Little Boxes can be installed in several ways depending on your platform and preferences.

## Pre-built Binaries

Download the latest release for your platform from the [Releases](https://github.com/timlinux/little-boxes-go/releases) page:

| Platform | Package |
|----------|---------|
| Linux | `little-boxes-linux-amd64` |
| macOS Intel | `little-boxes-darwin-amd64` |
| macOS Apple Silicon | `little-boxes-darwin-arm64` |
| Windows | `little-boxes-windows-amd64.exe` |

### Linux

```bash
# Download the binary
wget https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-linux-amd64

# Make it executable
chmod +x little-boxes-linux-amd64

# Run it
./little-boxes-linux-amd64
```

### macOS

macOS binaries are not signed. To run them:

```bash
# Download the binary (Intel or Apple Silicon)
curl -LO https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-darwin-amd64

# Remove quarantine attribute
xattr -d com.apple.quarantine little-boxes-darwin-amd64

# Make executable and run
chmod +x little-boxes-darwin-amd64
./little-boxes-darwin-amd64
```

### Windows

Download `little-boxes-windows-amd64.exe` and run it from the command prompt or PowerShell.

## Using Nix Flakes

If you have Nix with flakes enabled, this is the easiest way to install:

```bash
# Run directly without installing
nix run github:timlinux/little-boxes-go

# Install to your profile
nix profile install github:timlinux/little-boxes-go

# Enter development shell
nix develop github:timlinux/little-boxes-go
```

## From Source

### Prerequisites

- Go 1.21 or later
- Git

### Build Steps

```bash
# Clone the repository
git clone https://github.com/timlinux/little-boxes-go.git
cd little-boxes

# Build the binary
go build -o little-boxes .

# Run the game
./little-boxes
```

### Using Make

If you have `make` installed:

```bash
# Build
make build

# Run
make run

# Build and run
make
```

## Verifying Installation

After installation, verify the game works:

```bash
./little-boxes --version
```

You should see output like:

```
Little Boxes v1.0.0
```

## Next Steps

- [Quick Start](quick-start.md) - Learn the basics
- [How to Play](../guide/how-to-play.md) - Full gameplay guide
