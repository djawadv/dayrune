# Day Rune

A desktop Pomodoro timer with a task list, stats, and themes, built with Wails v2 (Go + Svelte/TypeScript).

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

---

## Development

```bash
# Linux (webkit2gtk-4.1)
wails dev -tags webkit2_41

# macOS / Windows
wails dev
```

## Build from Source

```bash
# Linux (webkit2gtk-4.1)
wails build -tags webkit2_41

# macOS / Windows
wails build
```

The compiled binary is written to `build/bin/dayrune`.

## Tests

```bash
go test ./...
cd frontend && npm run check
```
