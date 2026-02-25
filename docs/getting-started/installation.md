# Installation

Little Boxes can be installed in several ways. Choose the method that works best for your platform.

## Quick Install

=== ":fontawesome-brands-linux: Linux"

    ```bash
    # Download
    curl -LO https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-linux-amd64

    # Make executable
    chmod +x little-boxes-linux-amd64

    # Run
    ./little-boxes-linux-amd64
    ```

=== ":fontawesome-brands-apple: macOS"

    ```bash
    # Download (choose your architecture)
    # For Intel Mac:
    curl -LO https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-darwin-amd64

    # For Apple Silicon (M1/M2/M3):
    curl -LO https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-darwin-arm64

    # Remove quarantine and make executable
    xattr -d com.apple.quarantine little-boxes-darwin-*
    chmod +x little-boxes-darwin-*

    # Run
    ./little-boxes-darwin-amd64  # or darwin-arm64
    ```

    !!! warning "Unsigned Binary"
        See [macOS: Running Unsigned Apps](#macos-running-unsigned-apps) below for detailed instructions.

=== ":fontawesome-brands-windows: Windows"

    1. Download [`little-boxes-windows-amd64.exe`](https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-windows-amd64.exe)
    2. When Windows SmartScreen appears, click **"More info"**
    3. Click **"Run anyway"**

    !!! warning "SmartScreen Warning"
        See [Windows: SmartScreen Warning](#windows-smartscreen-warning) below for detailed instructions.

---

## Detailed Installation Instructions

### :fontawesome-brands-linux: Linux

#### Download and Run

```bash
# Create a directory for the game (optional)
mkdir -p ~/games
cd ~/games

# Download the latest release
curl -LO https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-linux-amd64

# Make it executable
chmod +x little-boxes-linux-amd64

# Run the game
./little-boxes-linux-amd64
```

#### Install System-Wide (Optional)

```bash
# Move to a directory in your PATH
sudo mv little-boxes-linux-amd64 /usr/local/bin/little-boxes

# Now you can run from anywhere
little-boxes
```

#### Create Desktop Entry (Optional)

Create `~/.local/share/applications/little-boxes.desktop`:

```ini
[Desktop Entry]
Name=Little Boxes
Comment=A competitive star-collecting game
Exec=/usr/local/bin/little-boxes
Terminal=true
Type=Application
Categories=Game;
```

---

### :fontawesome-brands-apple: macOS: Running Unsigned Apps

The macOS binaries are **not signed** with an Apple Developer certificate. This means macOS will block them by default. Here's how to run them safely:

#### Method 1: Remove Quarantine (Recommended)

This is the quickest method:

```bash
# Download the binary
curl -LO https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-darwin-arm64

# Remove the quarantine attribute
xattr -d com.apple.quarantine little-boxes-darwin-arm64

# Make it executable
chmod +x little-boxes-darwin-arm64

# Run
./little-boxes-darwin-arm64
```

#### Method 2: System Settings

If you've already tried to run the app and it was blocked:

1. Open **System Settings** (or System Preferences on older macOS)
2. Go to **Privacy & Security**
3. Scroll down to the **Security** section
4. You should see a message about the blocked app
5. Click **"Allow Anyway"**
6. Run the app again
7. Click **"Open"** in the dialog that appears

<figure markdown>
  ![macOS Security Settings](../assets/images/macos-security.png){ width="500" }
  <figcaption>Look for the "Allow Anyway" button in Privacy & Security settings</figcaption>
</figure>

#### Method 3: Right-Click to Open

1. In Finder, navigate to where you downloaded the binary
2. **Right-click** (or Control-click) on the file
3. Select **"Open"** from the context menu
4. Click **"Open"** in the dialog that appears

!!! tip "First Time Only"
    You only need to do this once per binary. After allowing it, the app will run normally.

#### Which Binary Do I Need?

| Mac Type | Binary |
|----------|--------|
| M1, M2, M3 (Apple Silicon) | `little-boxes-darwin-arm64` |
| Intel Mac | `little-boxes-darwin-amd64` |

To check your Mac type: Click the Apple menu → **About This Mac** → look for "Chip" or "Processor".

---

### :fontawesome-brands-windows: Windows: SmartScreen Warning

Windows SmartScreen may show a warning because the app is from an "unknown publisher" (it's not signed with a Microsoft certificate).

#### Running the App

1. **Download** [`little-boxes-windows-amd64.exe`](https://github.com/timlinux/little-boxes-go/releases/latest/download/little-boxes-windows-amd64.exe)

2. **Double-click** the downloaded file

3. **SmartScreen appears:**

    <figure markdown>
      ![Windows SmartScreen](../assets/images/windows-smartscreen-1.png){ width="400" }
      <figcaption>Windows protected your PC dialog</figcaption>
    </figure>

4. **Click "More info"** (the link under the warning text)

5. **Click "Run anyway"**

    <figure markdown>
      ![Windows SmartScreen Run Anyway](../assets/images/windows-smartscreen-2.png){ width="400" }
      <figcaption>After clicking "More info", the "Run anyway" button appears</figcaption>
    </figure>

6. The game will start!

!!! tip "Run from Command Prompt for Best Experience"
    For the best terminal experience on Windows, run the game from Windows Terminal or Command Prompt:
    ```cmd
    cd Downloads
    little-boxes-windows-amd64.exe
    ```

---

## Alternative Installation Methods

### Using Nix Flakes

If you have [Nix](https://nixos.org/) with flakes enabled:

```bash
# Run directly without installing
nix run github:timlinux/little-boxes-go

# Or install to your profile
nix profile install github:timlinux/little-boxes-go
```

### From Source

Build from source if you have Go installed:

```bash
# Clone the repository
git clone https://github.com/timlinux/little-boxes-go.git
cd little-boxes-go

# Build
go build -o little-boxes .

# Run
./little-boxes
```

#### Build Requirements

- Go 1.21 or later
- On Linux: `libasound2-dev` (for audio support)

```bash
# Ubuntu/Debian
sudo apt-get install libasound2-dev

# Fedora
sudo dnf install alsa-lib-devel

# Arch
sudo pacman -S alsa-lib
```

---

## Verifying Your Installation

After installation, verify the game works:

```bash
./little-boxes --version
```

You should see:

```
Little Boxes v1.0.0
```

---

## Troubleshooting

### Linux: "Permission denied"

Make sure the file is executable:

```bash
chmod +x little-boxes-linux-amd64
```

### Linux: Audio not working

Install ALSA development libraries:

```bash
sudo apt-get install libasound2-dev  # Debian/Ubuntu
```

### macOS: "Cannot be opened because it is from an unidentified developer"

Follow the [macOS instructions](#macos-running-unsigned-apps) above to allow the app.

### Windows: App doesn't start

Try running from Command Prompt to see any error messages:

```cmd
cd Downloads
little-boxes-windows-amd64.exe
```

### Terminal looks garbled

Make sure your terminal supports:

- Unicode (for braille characters)
- 256 colors (for best visuals)

Recommended terminals:

- **Linux**: Alacritty, Kitty, GNOME Terminal
- **macOS**: iTerm2, Terminal.app, Alacritty
- **Windows**: Windows Terminal, Alacritty

---

## Next Steps

- [Quick Start Guide](quick-start.md) - Learn the basics
- [How to Play](../guide/how-to-play.md) - Full gameplay guide
