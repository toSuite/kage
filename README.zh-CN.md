# kage (影)

[English](README.md) | 简体中文

[![CI](https://github.com/toSuite/kage/actions/workflows/ci.yml/badge.svg)](https://github.com/toSuite/kage/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/toSuite/kage)](https://github.com/toSuite/kage/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

跨平台、零运行环境依赖的 **Emby / Jellyfin** 终端影音播放器，基于 **Go + Bubble Tea + MPV** 构建，专为 **Windows**、**macOS (Apple Silicon & Intel)** 与 **Linux** 设计。

---

## 核心特性

- **单文件静态编译**：`CGO_ENABLED=0` 静态构建（约 10 MB），除系统中的 `mpv` 外无任何外部运行时依赖。
- **三层方向键导航**：仅凭 `↑ ↓ ← →` 即可在「顶层服务器栏 ↔ 功能栏（继续观看 / 媒体库 / 搜索 / 收藏）↔ 内容列表 ↔ 播放详情」之间自由切换。
- **多服务器与设置管理**：支持多服务器无缝切换、别名编辑、固定 `DeviceId` 持久化、全局与单服独立 `User-Agent`，以及中英双语界面实时切换。
- **精准筛选与分类记忆**：支持按入库时间 / 上映年份 / 评分 / 名称 / 随机排序、升降序切换、自定义年份区间（如 `1995-2005`）与类型过滤，且每个媒体库分类独立持久化。
- **多天本地磁盘缓存与防抖**：海报缓存 30 天，分类 / 类型 / 季集 / 详情 / 相似推荐缓存 7 天，分页列表与搜索缓存 3 天，配合 300ms 防抖与请求去重锁大幅降低服务器压力；任意页面按 `r` 即可强制刷新。
- **Sixel 高清封面**：在 Windows Terminal、KDE Konsole、iTerm2、WezTerm 等支持 Sixel 的终端中原生渲染高清封面图。
- **MPV 硬件解码、60fps 插帧与心跳同步**：按平台自动启用 `d3d11va` / `videotoolbox` / `auto-safe` 硬解、支持可选 60fps 平滑插帧、通过 MPV IPC 每秒实时显示缓冲进度与下载速度，并每 10 秒上报播放心跳实现多端续播。

---

## 依赖安装

系统只需安装 [`mpv`](https://mpv.io/)：

| 平台 | 安装命令 |
| :--- | :--- |
| **Windows** | `winget install shinchiro.mpv` |
| **macOS** | `brew install mpv` |
| **Arch / CachyOS** | `sudo pacman -S mpv` |
| **Debian / Ubuntu** | `sudo apt install mpv` |

---

## 安装方式

### 1. Homebrew（macOS & Linux）
会自动安装依赖 `mpv`：
```bash
brew install toSuite/tap/kage
```

### 2. Scoop（Windows）
```powershell
scoop bucket add tosuite https://github.com/toSuite/scoop-bucket
scoop install kage
```

### 3. 直接下载预编译二进制
前往 [GitHub Releases](https://github.com/toSuite/kage/releases) 下载对应平台的压缩包。

### 4. 通过 Go 安装
```bash
go install github.com/toSuite/kage@latest
```

### 5. 从源码编译
```bash
go build -o kage .
```

---

## 基本用法

```bash
kage          # 启动交互式 TUI 界面
kage login    # 添加或登录 Emby / Jellyfin 服务器
kage config   # 显示配置文件路径
kage version  # 显示当前版本
```

---

## 快捷键速查

| 场景 | 按键 | 说明 |
| :--- | :--- | :--- |
| **通用** | `↑` / `↓` (`k` / `j`) | 移动光标（列表顶部向上进入功能/排序栏 → 服务器栏；媒体库底部向下自动翻页） |
| | `←` / `→` (`h` / `l`) | 返回 / 上一页 / 进入详情 / 切换选项 |
| | `Enter` | 确认 / 立即播放 |
| | `f` | 切换云端收藏（`♥`） |
| | `r` | 清除当前视图缓存并强制刷新 |
| | `s` | 打开**设置**（服务器管理、全局 User-Agent、界面语言、默认 60fps、清理缓存） |
| | `q` / `Ctrl+C` | 退出 |
| **首页** | `1` / `2` / `3` / `4` | 切换至 继续观看 / 媒体库 / 搜索 / 收藏 |
| | `/` | 聚焦搜索输入框 |
| **媒体库** | `o` / `O` | 切换排序字段 / 切换升序与降序 |
| | `y` / `Y` | 切换年份预设 / 输入自定义年份区间（如 `1995-2005`、`2020-`、`-1989`） |
| | `g` / `G` | 打开类型筛选 / 清除类型筛选 |
| | `[` / `]` 或 `PgUp`/`PgDn` | 上一页 / 下一页 |
| **详情页** | `→` | 立即播放（默认焦点）或切换 片源 / 音轨 / 字幕 / 60fps |
| | `m` | 打开**相似推荐（More Like This）** |

---

## 配置与缓存路径

所有运行数据均存放在各操作系统标准的用户目录中：

- **配置文件（`config.json`，权限 `0600`）**：
  - Windows：`%AppData%\kage\config.json`
  - macOS：`~/Library/Application Support/kage/config.json`
  - Linux：`~/.config/kage/config.json`
- **本地磁盘缓存（`cache/<serverHash>/`）**：
  - Windows：`%LocalAppData%\kage\cache\`
  - macOS：`~/Library/Caches/kage/cache/`
  - Linux：`~/.cache/kage/cache/`

---

## 项目结构

```text
kage/
├── main.go                     # CLI 入口
├── internal/
│   ├── config/                 # 多服务器持久化配置与媒体库筛选记忆
│   ├── emby/                   # Emby/Jellyfin REST 客户端、心跳同步与磁盘缓存
│   ├── i18n/                   # 内置中英双语本地化
│   ├── player/                 # MPV 启动器、实时缓冲遥测与跨平台 IPC
│   └── tui/                    # Bubble Tea 界面（主状态机、异步命令、浏览、设置、播放配置、Sixel 封面）
└── .github/workflows/
    ├── ci.yml                  # PR/Push CI：gofmt、vet、race 测试、golangci-lint、Windows 测试与跨平台构建
    └── release.yml             # 基于 v* 标签的 GoReleaser 多平台自动发版流水线
```

## 开源协议

[MIT](LICENSE)
