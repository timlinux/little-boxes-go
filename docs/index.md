# Little Boxes

<div class="hero" markdown>

![Little Boxes Menu](assets/images/menu.png){ width="600" }

**A competitive star-collecting game for two players**

[:material-download: Download](https://github.com/timlinux/little-boxes-go/releases){ .md-button .md-button--primary }
[:material-github: View Source](https://github.com/timlinux/little-boxes-go){ .md-button }

</div>

---

## What is Little Boxes?

Little Boxes is a fast-paced, physics-driven arcade game where two players compete to collect falling stars while defending their home bases. Built with Go, it features:

- **Stunning braille-based terminal graphics** with 2x4 subcell resolution
- **Realistic physics simulation** with particle effects
- **Intelligent AI opponent** using behaviour trees
- **Progressive difficulty** that increases each round

<div class="feature-grid" markdown>

<div class="feature-card" markdown>

### :material-star: Collect Stars

Gather falling stars before they explode. Distance from your base determines your score!

</div>

<div class="feature-card" markdown>

### :material-shield: Defend Your Base

Your energy drains when away from home. Balance offence and defence!

</div>

<div class="feature-card" markdown>

### :material-robot: Smart AI

Play against an intelligent AI that adapts to the situation and avoids danger.

</div>

<div class="feature-card" markdown>

### :material-monitor: Beautiful Graphics

High-resolution braille rendering creates stunning visuals in your terminal.

</div>

</div>

## Screenshots

<div class="screenshot-gallery" markdown>

![Gameplay](assets/images/gameplay.png)

![Game Over](assets/images/gameover.png)

</div>

## Quick Start

=== "Nix Flakes"

    ```bash
    # Run directly
    nix run github:timlinux/little-boxes-go
    ```

=== "From Source"

    ```bash
    git clone https://github.com/timlinux/little-boxes-go.git
    cd little-boxes
    go build -o little-boxes .
    ./little-boxes
    ```

=== "Pre-built Binary"

    Download from the [Releases](https://github.com/timlinux/little-boxes-go/releases) page.

## Support the Project

Little Boxes is **free and open source**, built with love during nights and weekends.

[:heart: Sponsor on GitHub](https://github.com/sponsors/timlinux){ .sponsor-button }

---

<p align="center">
  Made with :heart: by <a href="https://kartoza.com">Kartoza</a> |
  <a href="https://github.com/sponsors/timlinux">Donate!</a> |
  <a href="https://github.com/timlinux/little-boxes-go">GitHub</a>
</p>
