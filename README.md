# Day Rune

A calm, responsive desktop Pomodoro timer with a task list, focus statistics, and curated themes — built with **Wails v2** (Go + Svelte/TypeScript) and local SQLite persistence.

## Features

- **Authoritative Go Timer:** Derives remaining time and ring progress from an absolute end timestamp (`endsAt`), staying accurate across window reloads and system sleep.
- **Task List:** Add, select, rename (double-click), check off (with spring + strikethrough + FLIP reordering), and delete tasks.
- **Statistics:** Today / This week / This month / All time focus totals, proportional bar chart (`Week` / `Month` / `All time`), 12-week activity heatmap, and two-click **Reset data**.
- **Themes & Typography:** 6 built-in themes (Catppuccin Mocha, Gruvbox, Nord, Everforest, Rosé Pine, Tokyo Night), bundled **Inter** font (offline, zero network requests), plus a themed system-font selector.
- **Motion & Accessibility:** `--speed`-scaled animations, `prefers-reduced-motion` and in-app **Reduce motion** support, and full keyboard navigation.
- **Notifications & Sound:** Native desktop notifications, looping completion chime (stops when you click the notification toast or interact with the timer), and a live sidebar timer indicator when browsing other tabs.

## Keyboard Shortcuts

| Key | Action |
|---|---|
| `Space` | Start / Pause timer |
| `R` | Reset timer |
| `N` | Focus the new task input |
| `1` – `4` | Switch screens (Focus, Stats, Themes, Settings) |

---

## Download & Install

Grab the latest release from the [GitHub Releases](https://github.com/djawadv/dayrune/releases) page:

### Windows
- **Installer (recommended):** Download `dayrune-amd64-installer.exe` and run it. It automatically checks for and installs the Microsoft Edge WebView2 Runtime if needed, installs Day Rune, and adds Start Menu & Desktop shortcuts.
- **Portable:** Download `dayrune-windows-amd64.zip`, extract, and run `dayrune.exe`.

### Arch Linux (and Arch-based distros)
Download `dayrune-1.0.0-1-x86_64.pkg.tar.zst` from Releases and install with `pacman`:
```bash
sudo pacman -U dayrune-*-x86_64.pkg.tar.zst
```
Or build from source using the included `PKGBUILD`:
```bash
cd packaging/arch && makepkg -si
```

### Linux (AppImage / Tarball)
- **AppImage (any distro):** Download `DayRune-x86_64.AppImage`, make it executable, and run:
  ```bash
  chmod +x DayRune-x86_64.AppImage
  ./DayRune-x86_64.AppImage
  ```
- **Tarball:** Download `dayrune-linux-amd64.tar.gz`, extract, and run `./dayrune` (requires `gtk3` and `webkit2gtk-4.1`).

### NixOS / Nix (Flakes)
Run directly or install to your profile:
```bash
nix run github:djawadv/dayrune
nix profile install github:djawadv/dayrune
```
Or add it as a flake input in `/etc/nixos/flake.nix`:
```nix
inputs.dayrune.url = "github:djawadv/dayrune";
# Then in environment.systemPackages:
# inputs.dayrune.packages.${pkgs.system}.default
```

---

## Project Structure

```text
.
├── main.go                     # Wails app entry & window options
├── app.go                      # Go methods bound to the frontend
├── internal/
│   ├── db/                     # SQLite schema, tasks, settings & stats queries
│   ├── fonts/                  # Cross-platform system font discovery
│   ├── notify/                 # Desktop notifications & looping WAV chime
│   └── timer/                  # Authoritative timer service & unit tests
├── frontend/src/
│   ├── styles/                 # Design tokens (tokens.css) & motion spec (motion.css)
│   ├── lib/                    # Stores, Wails API wrappers, themes & sound
│   ├── components/             # Ring, Digits, Sidebar, TaskRow, BarChart, Heatmap, etc.
│   └── screens/                # Focus, Stats, Themes, Settings
└── packaging/
    ├── arch/PKGBUILD           # Arch Linux package definition
    └── linux/dayrune.desktop   # Desktop entry for Linux launchers
```

---

## Development & Building from Source

```bash
# Run in dev mode (Linux)
wails dev -tags webkit2_41

# Build production binary (Linux)
wails build -tags webkit2_41

# Run in dev mode / build (macOS & Windows)
wails dev
wails build
```

### Tests & Type Check

```bash
go test -v ./internal/...
cd frontend && npm run check
```
