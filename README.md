# kage (影)

A lightweight, single-binary terminal media client for **Emby** and **Jellyfin**, built with **Go + Bubble Tea + MPV**.  
跨平台、零运行环境依赖的 Emby / Jellyfin 终端影音播放器，专为 **Windows / macOS (Apple Silicon & Intel) / Linux (Arch & CachyOS)** 设计。

---

## Features / 核心特性

- **Single Static Binary / 单文件零依赖**：`CGO_ENABLED=0` 静态编译（~10 MB），唯一外部依赖是系统中的 `mpv`。
- **3-Tier Arrow-Key Navigation / 三层方向键导航**：纯靠 `↑ ↓ ← →` 即可在「顶层服务器栏 ↔ 功能栏（继续观看 / 媒体库 / 搜索 / 收藏）↔ 内容列表 ↔ 详情配置」之间自由穿梭。
- **Multi-Server & Settings / 多服务器与设置**：支持多服务器切换、别名编辑、固定 `DeviceId` 持久化、全局与单服独立 `User-Agent`、中英双语 i18n 实时切换。
- **Library Filtering & Persistence / 精准筛选与分类固化**：支持入库时间 / 上映年份 / 评分 / 名称 / 随机排序、升降序、自定义年份区间（如 `1995-2005`）、类型云过滤，每个媒体库分类独立持久化。
- **Multi-Day Disk Cache & Debounce / 多天本地磁盘缓存与防抖**：海报（30 天）、分类 / 类型 / 季集 / 详情 / 相似推荐（7 天）、分页 / 搜索（3 天），配合 300ms 防抖与并发锁大幅降低服务器请求压力；任意页面按 `r` 强制刷新。
- **Sixel HD Cover Art / Sixel 高清封面**：在 Windows Terminal、KDE Konsole (CachyOS)、iTerm2、WezTerm 等终端原生渲染像素级高清封面。
- **MPV Hardware Decoding + 60fps + Heartbeat / 硬件解码、插帧与心跳同步**：按平台自动启用 `d3d11va` / `videotoolbox` / `auto-safe` 硬解、原生 60fps 平滑插帧、每秒实时显示缓冲进度与网速，并每 10 秒通过 IPC 上报 Emby 播放心跳实现多端续播。

---

## Prerequisites / 依赖安装

Only [`mpv`](https://mpv.io/) is required on your system:

| Platform | Command |
| :--- | :--- |
| **Windows** | `winget install shinchiro.mpv` |
| **macOS** | `brew install mpv` |
| **Arch / CachyOS** | `sudo pacman -S mpv` |
| **Debian / Ubuntu** | `sudo apt install mpv` |

---

## Installation / 安装与使用

### 1. Download Binary / 直接下载二进制
Download the pre-built archive for your platform from [GitHub Releases](https://github.com/toSuite/kage/releases).

### 2. Install via Go / 通过 Go 一键安装
```bash
go install github.com/toSuite/kage@latest
```

### 3. Build from Source / 源码编译
```bash
go build -o kage .
```

```bash
kage          # Launch interactive TUI / 启动交互界面
kage login    # Add or sign in to a server / 添加或登录服务器
kage config   # Show config file path / 显示配置文件路径
kage version  # Show version / 显示版本信息
```

---

## Keybindings / 快捷键速查

| Context | Key | Action |
| :--- | :--- | :--- |
| **Global / 通用** | `↑` / `↓` (`k` / `j`) | Move cursor (top of list → tabs/sort bar → server bar; bottom of library → auto next page) |
| | `←` / `→` (`h` / `l`) | Back / Previous page / Enter detail / Cycle options |
| | `Enter` | Confirm / Instant Play |
| | `f` | Toggle cloud favorite (`♥`) |
| | `r` | Clear current cache & force refresh |
| | `s` | Open **Settings** (Servers, Global User-Agent, Language, Default 60fps, Clear Cache) |
| | `q` / `Ctrl+C` | Quit |
| **Home / 首页** | `1` / `2` / `3` / `4` | Resume / Libraries / Search / Favorites |
| | `/` | Focus search input |
| **Library / 媒体库** | `o` / `O` | Cycle sort field / Toggle ascending & descending |
| | `y` / `Y` | Cycle year preset / Custom year range (`1995-2005`, `2020-`, `-1989`) |
| | `g` / `G` | Open genre filter / Clear genre filter |
| | `[` / `]` or `PgUp`/`PgDn` | Previous / Next page |
| **Detail / 详情页** | `→` | Play now (default focus) or cycle Source / Audio / Subtitle / 60fps |
| | `m` | Open **More Like This** (Similar titles) |

---

## Persistence & Cache / 数据与缓存路径

All runtime data is stored in OS-standard user directories and kept outside the repository:

- **Config (`config.json`, mode `0600`)**:
  - Windows: `%AppData%\kage\config.json`
  - macOS: `~/Library/Application Support/kage/config.json`
  - Linux: `~/.config/kage/config.json`
- **Disk Cache (`cache/<serverHash>/`)**:
  - Windows: `%LocalAppData%\kage\cache\`
  - macOS: `~/Library/Caches/kage/cache/`
  - Linux: `~/.cache/kage/cache/`

---

## Project Layout / 项目结构

```text
kage/
├── main.go                     # CLI entry point
├── internal/
│   ├── config/                 # Persistent multi-server config & library filters
│   ├── emby/                   # Emby/Jellyfin REST client, heartbeat & disk cache
│   ├── i18n/                   # Built-in zh/en localization
│   ├── player/                 # MPV launcher, live buffer telemetry & cross-platform IPC
│   └── tui/                    # Bubble Tea views (model, commands, browse, settings, playconfig, Sixel cover)
└── .github/workflows/
    ├── ci.yml                  # PR/push CI: gofmt, vet, race tests, golangci-lint, Windows test & cross-build
    └── release.yml             # Tag (v*) / manual multi-platform Release builder
```

## Release / 发版流程

Push a semantic version tag to trigger automated builds for Windows, macOS (arm64/amd64), and Linux (amd64/arm64):

```bash
git tag v0.1.0
git push origin v0.1.0
```
