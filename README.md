# Day Rune

A desktop Pomodoro timer with a task list, stats, and themes, built with Wails v2 (Go + Svelte/TypeScript).

## Development

```bash
# Linux (webkit2gtk-4.1)
wails dev -tags webkit2_41

# macOS / Windows
wails dev
```

## Build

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
