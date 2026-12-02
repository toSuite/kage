# kage

English | [简体中文](README.zh-CN.md)

[![CI](https://github.com/toSuite/kage/actions/workflows/ci.yml/badge.svg)](https://github.com/toSuite/kage/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/toSuite/kage)](https://github.com/toSuite/kage/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight, single-binary terminal media client for **Emby** and **Jellyfin**, built with **Go + Bubble Tea + MPV** for **Windows**, **macOS (Apple Silicon & Intel)**, and **Linux**.

---

## Features

- **Single Static Binary**: Compiled with `CGO_ENABLED=0` (~10 MB) with zero runtime dependencies other than `mpv`.
- **3-Tier Arrow-Key Navigation**: Effortlessly navigate across the top server bar, tab bar (Resume / Libraries / Search / Favorites), item lists, and playback details using only `↑ ↓ ← →`.
- **Multi-Server & Settings**: Switch between multiple servers, set custom aliases, persist a stable `DeviceId`, configure global or per-server `User-Agent`, and toggle UI language (`en` / `zh`) live.
- **Library Filtering & Persistence**: Sort by date added, release year, rating, title, or random; toggle ascending/descending; filter by custom year ranges (e.g. `1995-2005`) and genres — all saved independently per library.
- **Multi-Day Disk Cache & Debounce**: Local disk caching for posters (30 days), categories / genres / seasons / episodes / details / similar titles (7 days), and library pages / search results (3 days), paired with 300ms debounce and in-flight request deduplication. Press `r` anywhere to force refresh.
- **Sixel HD Cover Art**: Renders crisp native Sixel cover artwork in supported terminals (Windows Terminal, KDE Konsole, iTerm2, WezTerm, etc.).
- **MPV Hardware Decoding, 60fps & Heartbeat Sync**: Automatically selects platform hardware decoding (`d3d11va` / `videotoolbox` / `auto-safe`), supports optional 60fps motion interpolation, displays live buffer progress & download speed via MPV IPC, and reports playback heartbeats every 10 seconds for cross-device resume.

---

## Prerequisites

Only [`mpv`](https://mpv.io/) is required on your system:

| Platform | Command |
| :--- | :--- |
| **Windows** | `winget install shinchiro.mpv` |
| **macOS** | `brew install mpv` |
| **Arch / CachyOS** | `sudo pacman -S mpv` |
| **Debian / Ubuntu** | `sudo apt install mpv` |

---

## Installation

### 1. Homebrew (macOS & Linux)
Automatically installs `mpv` as a dependency:
```bash
brew install toSuite/tap/kage
```

### 2. Scoop (Windows)
```powershell
scoop bucket add tosuite https://github.com/toSuite/scoop-bucket
scoop install kage
```

### 3. Download Pre-built Binary
Download the archive for your platform from [GitHub Releases](https://github.com/toSuite/kage/releases).

### 4. Install via Go
```bash
go install github.com/toSuite/kage@latest
```

### 5. Build from Source
```bash
go build -o kage .
```

---

## Usage

```bash
kage          # Launch interactive TUI
kage login    # Add or sign in to a server
kage config   # Print config file path
kage version  # Print version
```

---

## Keybindings

| Context | Key | Action |
| :--- | :--- | :--- |
| **Global** | `↑` / `↓` (`k` / `j`) | Move cursor (top of list → tabs/sort bar → server bar; bottom of library → auto next page) |
| | `←` / `→` (`h` / `l`) | Back / Previous page / Enter detail / Cycle options |
| | `Enter` | Confirm / Play |
| | `f` | Toggle cloud favorite (`♥`) |
| | `r` | Clear current view cache & force refresh |
| | `s` | Open **Settings** (Servers, Global User-Agent, Language, Default 60fps, Clear Cache) |
| | `q` / `Ctrl+C` | Quit |
| **Home** | `1` / `2` / `3` / `4` | Switch to Resume / Libraries / Search / Favorites |
| | `/` | Focus search input |
| **Library** | `o` / `O` | Cycle sort field / Toggle ascending & descending |
| | `y` / `Y` | Cycle year preset / Enter custom year range (`1995-2005`, `2020-`, `-1989`) |
| | `g` / `G` | Open genre filter / Clear genre filter |
| | `[` / `]` or `PgUp`/`PgDn` | Previous / Next page |
| **Detail** | `→` | Play now (default focus) or cycle Source / Audio / Subtitle / 60fps |
| | `m` | Open **More Like This** (Similar titles) |

---

## Configuration & Cache Paths

All runtime data is stored in OS-standard user directories:

- **Config (`config.json`, mode `0600`)**:
  - Windows: `%AppData%\kage\config.json`
  - macOS: `~/Library/Application Support/kage/config.json`
  - Linux: `~/.config/kage/config.json`
- **Disk Cache (`cache/<serverHash>/`)**:
  - Windows: `%LocalAppData%\kage\cache\`
  - macOS: `~/Library/Caches/kage/cache/`
  - Linux: `~/.cache/kage/cache/`

---

## Project Layout

```text
kage/
├── main.go                     # CLI entry point
├── internal/
│   ├── config/                 # Persistent multi-server config & per-library filters
│   ├── emby/                   # Emby/Jellyfin REST client, heartbeat & disk cache
│   ├── i18n/                   # Built-in en/zh localization
│   ├── player/                 # MPV launcher, live buffer telemetry & cross-platform IPC
│   └── tui/                    # Bubble Tea views (model, commands, browse, settings, playconfig, Sixel cover)
└── .github/workflows/
    ├── ci.yml                  # PR/push CI: gofmt, vet, race tests, golangci-lint, Windows test & cross-build
    └── release.yml             # GoReleaser multi-platform release pipeline on v* tags
```

## License

[MIT](LICENSE)
