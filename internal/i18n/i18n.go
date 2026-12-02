package i18n

import (
	"fmt"
	"os"
	"strings"
	"sync"
)

type Lang string

const (
	ZH Lang = "zh"
	EN Lang = "en"
)

var (
	mu      sync.RWMutex
	current Lang = ZH
)

// Init sets the active language from config ("auto", "zh", "en").
func Init(pref string) {
	mu.Lock()
	defer mu.Unlock()
	switch strings.ToLower(strings.TrimSpace(pref)) {
	case "en", "english":
		current = EN
	case "zh", "zh-cn", "chinese":
		current = ZH
	default:
		current = detectSystemLang()
	}
}

func detectSystemLang() Lang {
	for _, env := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		v := strings.ToLower(os.Getenv(env))
		if v == "" {
			continue
		}
		if strings.HasPrefix(v, "zh") {
			return ZH
		}
		if strings.HasPrefix(v, "en") {
			return EN
		}
	}
	// Default to ZH when no POSIX locale env is set (e.g. standard Windows)
	return ZH
}

func Current() Lang {
	mu.RLock()
	defer mu.RUnlock()
	return current
}

func DisplayName(pref string) string {
	switch strings.ToLower(strings.TrimSpace(pref)) {
	case "en":
		return "English (en)"
	case "zh":
		return "简体中文 (zh)"
	default:
		if Current() == EN {
			return "Auto (English)"
		}
		return "自动 (简体中文)"
	}
}

// T looks up a localized string by key.
func T(key string) string {
	mu.RLock()
	lang := current
	mu.RUnlock()

	if lang == EN {
		if s, ok := enDict[key]; ok {
			return s
		}
	}
	if s, ok := zhDict[key]; ok {
		return s
	}
	return key
}

// Tf formats a localized string by key.
func Tf(key string, args ...any) string {
	return fmt.Sprintf(T(key), args...)
}

var zhDict = map[string]string{
	"not_logged_in":         "未登录",
	"loading":               "加载中...",
	"empty":                 "暂无内容",
	"error_prefix":          "✗ 错误: ",
	"add_short":             "+ 添加",
	"add_server":            "+ 添加新服务器",
	"tab_resume":            "1 继续观看",
	"tab_libraries":         "2 媒体库",
	"tab_search":            "3 搜索",
	"tab_favorites":         "4 收藏",
	"sort_date_added":       "入库时间",
	"sort_year":             "上映年份",
	"sort_rating":           "评分",
	"sort_name":             "名称",
	"sort_random":           "随机",
	"year_all":              "全部",
	"year_recent3":          "近3年",
	"year_label":            "年份",
	"genre_label":           "类型",
	"genre_all":             "全部",
	"genre_all_full":        "全部类型（不过滤）",
	"genre_picker_title":    "选择类型过滤: ",
	"genre_picker_help":     "↑↓ 选择类型  •  →/Enter 应用过滤  •  r 刷新类型云  •  ←/Esc 取消",
	"current_tag":           " [当前]",
	"servers_title":         "设置 (Settings)",
	"sec_servers":           "── 服务器 ──────────────────────────",
	"sec_general":           "── 常规设置 ────────────────────────",
	"sec_about":             "── 关于 ────────────────────────────",
	"about_version":         "版本: %s",
	"about_github":          "项目: %s",
	"global_ua":             "⚙ 全局 User-Agent: %s",
	"global_lang":           "⚙ 界面语言 / Language: %s",
	"global_interp":         "⚙ 默认 60fps 插帧: %s",
	"global_autoplay_next":  "⚙ 剧集自动连播下一集: %s",
	"cfg_on":                "开启",
	"cfg_off":               "关闭",
	"clear_cache":           "🗑 清空当前服务器本地磁盘缓存",
	"st_cache_cleared":      "已清空当前服务器本地缓存（保留海报）",
	"new_ua_prompt":         "新 User-Agent: ",
	"servers_help":          "↑↓ 选择  •  →/Enter 切换/修改  •  e 编辑服务器  •  a 添加  •  d 删除  •  ←/Esc 返回",
	"login_edit_title":      "编辑服务器设置",
	"login_edit_hint":       "（密码留空可仅修改别名或 User-Agent）",
	"login_add_title":       "添加 Emby / Jellyfin 服务器（DeviceId 已固定持久化）",
	"login_lbl_url":         "服务器地址:",
	"login_lbl_user":        "用户名:    ",
	"login_lbl_pass":        "密码:      ",
	"login_lbl_alias":       "别名:      ",
	"login_lbl_ua":          "User-Agent:",
	"login_help":            "Tab/↑↓ 切换输入框  •  Enter 保存/登录  •  Esc 返回",
	"cfg_title":             "播放配置: ",
	"cfg_no_source":         "无可用媒体源",
	"cfg_play_now":          "▶ 开始播放",
	"cfg_play_now_hint":     "▸ ▶ 开始播放  [→ / Enter]",
	"cfg_video":             "视频版本:",
	"cfg_audio":             "音频轨道:",
	"cfg_sub":               "字幕轨道:",
	"cfg_interp":            "60fps插帧:",
	"cfg_switch_hint":       "  [→ 切换]",
	"cfg_default_audio":     "默认音轨",
	"cfg_default_sub":       "默认字幕",
	"cfg_sub_off":           "关闭字幕",
	"cfg_interp_oversample": "60fps 平滑 (oversample)",
	"cfg_interp_mitchell":   "60fps 柔和 (mitchell)",
	"cfg_interp_off":        "关闭 (原帧率)",
	"cfg_similar_btn":       "✦ 同类型推荐",
	"cfg_similar_hint":      "▸ ✦ 同类型推荐  [→ / m]",
	"cfg_similar_key":       "(按 m)",
	"cfg_help":              "→ 播放/切换  •  ↓ 改源/轨道/插帧/推荐  •  m 相似推荐  •  ← 返回  •  Enter 播放",
	"playing_title":         "正在播放: ",
	"playing_status":        "状态: ",
	"playing_hint1":         "MPV 窗口已立即拉起，Emby 播放心跳每 10 秒自动上报。",
	"next_up_title":         "即将播放下一集",
	"next_up_countdown":     "%d 秒后自动开始播放...",
	"next_up_help":          "Enter / → 立即播放下一集  •  ← / Esc 取消并返回列表",
	"st_checking_next":      "本集已播完，正在查找下一集...",
	"st_next_cancelled":     "已取消自动连播下一集",
	"playing_hint2":         "关闭 MPV 窗口自动返回列表；如缓冲卡住可按 Esc / q 强制停止并返回。",
	"custom_year_prompt":    "自定义年份区间: ",
	"page_info":             "  第 %d/%d 页 (共 %d 项)",
	"back_hint":             "(← 返回)",
	"lib_help":              "↓到底翻下页 • ←翻上页 • ↑到顶进排序(再↑退回库) • o/O 排序 • y/Y 年份 • g/G 类型 • f 收藏 • → 进入",
	"home_help":             "↑↓ 跨层移动（列表↔功能栏↔服务器） • ←→ 切换/进退 • f 收藏 • Enter 播放 • s 设置 • q 退出",
	"meta_orig":             "原名: ",
	"meta_year":             "年份: %d",
	"meta_played_count":     "已播%d次",
	"meta_played":           "已看✓",
	"meta_unplayed":         "未看%d集",
	"no_overview":           "暂无简介",
	"cli_desc":              "kage - 跨平台 Emby / Jellyfin 终端影音播放器 (MPV + 心跳进度同步)",
	"cli_usage":             "用法:",
	"cli_cmd_run":           "  kage          启动交互式终端界面",
	"cli_cmd_login":         "  kage login    添加或重新登录服务器",
	"cli_cmd_config":        "  kage config   显示配置文件路径",
	"cli_cmd_version":       "  kage version  显示版本信息",
	"tag_series":            "[剧集]",
	"tag_boxset":            "[合集]",
	"tag_external":          "[外挂]",
	"st_loading_resume":     "正在加载继续观看列表...",
	"st_loading_item":       "正在加载 %s...",
	"st_loading_seasons":    "正在加载剧集季列表...",
	"st_loading_episodes":   "正在加载剧集列表...",
	"st_loading_similar":    "正在加载同类型推荐...",
	"st_loading_genres":     "正在加载类型列表...",
	"st_loading_config":     "正在拉取视频版本、音轨、字幕和封面...",
	"st_loading_page":       "正在加载第 %d/%d 页...",
	"st_first_page":         "已经是第 1 页",
	"st_last_page":          "已经是最后一页（第 %d/%d 页）",
	"st_similar_title":      "相似推荐: %s",
	"st_similar_count":      "%s（共 %d 部）",
	"st_resume_count":       "继续观看: %d 项",
	"st_search_count":       "搜索结果: %d 项",
	"st_fav_count":          "我的收藏: %d 项",
	"st_episodes_count":     "共 %d 集",
	"st_lib_page":           "%s: 第 %d/%d 页（共 %d 项）",
	"st_fav_updating":       "正在更新收藏状态...",
	"st_fav_added":          "已收藏 ♥ %s",
	"st_fav_removed":        "已取消收藏: %s",
	"st_fav_err":            "更新收藏状态失败: %v",
	"st_genres_empty":       "该媒体库暂无可用类型标签",
	"st_genres_count":       "共 %d 个类型  •  ↑↓ 选择  •  →/Enter 确认  •  ←/Esc 取消",
	"st_genres_err":         "加载类型列表失败: %v",
	"st_genre_cleared":      "已清除类型过滤",
	"st_genre_filtering":    "正在按类型过滤: %s",
	"st_year_filtering":     "年份过滤: %s",
	"st_cfg_sources":        "共 %d 个视频版本  •  → 直接播放  •  ↓ 修改版本/音轨/字幕/插帧  •  ← 返回",
	"st_cfg_err":            "获取播放配置失败: %v",
	"st_cfg_no_sources":     "该影片没有可用的媒体源",
	"st_cfg_refreshing":     "正在强制刷新该影片可选源与轨道...",
	"st_play_starting":      "正在向服务器请求播放流并启动 MPV...",
	"st_play_starting_cfg":  "正在按所选配置启动 MPV 并缓冲...",
	"st_play_stopping":      "正在停止播放并上报进度...",
	"st_play_done":          "播放结束，进度已同步到服务器",
	"st_play_completed":     "本集已看完，进度已同步！",
	"st_auth_connecting":    "正在连接服务器并验证...",
	"st_auth_ok":            "登录成功，正在加载媒体库...",
	"st_srv_saved":          "已保存服务器设置: %s",
	"st_srv_updated":        "已更新服务器设置: %s",
	"st_srv_switched":       "已切换到服务器: %s，正在加载...",
	"st_srv_bar_hint":       "服务器: %s  •  按 e 编辑别名/设置  •  ↓ 返回功能栏",
	"st_srv_add_hint":       "按 Enter 添加新服务器",
	"st_srv_list_hint":      "已配置 %d 个服务器  •  ↑↓ 选择  •  →/Enter 切换  •  e 编辑  •  a 添加  •  d 删除",
	"st_srv_add_form":       "填写新服务器信息并按 Enter 登录（别名留空则顶部显示网址）",
	"st_srv_edit_form":      "编辑服务器（密码留空可仅修改别名，无需重新登录）",
	"st_ua_saved":           "全局 User-Agent 已更新并保存: %s",
	"st_search_hint":        "按 ↓ 或 Enter 输入搜索关键词",
	"st_searching":          "正在搜索: %s",
	"st_refreshing":         "正在强制刷新...",
	"mpv_not_found":         "未找到 mpv，请先安装 mpv 并确保它在 PATH 中",
	"mpv_start_err":         "启动 mpv 失败: %w",
	"mpv_started":           "已启动 MPV，正在连接视频流并缓冲...",
	"mpv_connecting":        "正在连接视频流 / 等待 302 跳转...（已等待 %ds）",
	"mpv_cached_dur":        "已缓冲 %.1fs",
	"mpv_speed":             "下载 %s",
	"mpv_first_frame_pct":   "正在加载首帧缓冲 %.0f%%（已等待 %ds）%s",
	"mpv_first_frame":       "正在连接流媒体并加载首帧...（已等待 %ds）%s",
	"mpv_buffering":         "网络缓冲中 %.0f%%  [%s]%s",
	"mpv_paused":            "已暂停  [%s]%s",
	"mpv_playing":           "播放中  [%s]%s",
	"mpv_stopped":           "已上报停止播放进度",
}

var enDict = map[string]string{
	"not_logged_in":         "Not signed in",
	"loading":               "Loading...",
	"empty":                 "No items",
	"error_prefix":          "✗ Error: ",
	"add_short":             "+ Add",
	"add_server":            "+ Add Server",
	"tab_resume":            "1 Resume",
	"tab_libraries":         "2 Libraries",
	"tab_search":            "3 Search",
	"tab_favorites":         "4 Favorites",
	"sort_date_added":       "Date Added",
	"sort_year":             "Year",
	"sort_rating":           "Rating",
	"sort_name":             "Name",
	"sort_random":           "Random",
	"year_all":              "All",
	"year_recent3":          "Last 3y",
	"year_label":            "Year",
	"genre_label":           "Genre",
	"genre_all":             "All",
	"genre_all_full":        "All Genres (No Filter)",
	"genre_picker_title":    "Filter by Genre: ",
	"genre_picker_help":     "↑↓ Select  •  →/Enter Apply  •  r Refresh  •  ←/Esc Cancel",
	"current_tag":           " [Active]",
	"servers_title":         "Settings",
	"sec_servers":           "── Servers ─────────────────────────",
	"sec_general":           "── General ─────────────────────────",
	"sec_about":             "── About ───────────────────────────",
	"about_version":         "Version: %s",
	"about_github":          "GitHub:  %s",
	"global_ua":             "⚙ Global User-Agent: %s",
	"global_lang":           "⚙ Language / 语言: %s",
	"global_interp":         "⚙ Default 60fps: %s",
	"global_autoplay_next":  "⚙ Auto-Play Next Episode: %s",
	"cfg_on":                "On",
	"cfg_off":               "Off",
	"clear_cache":           "🗑 Clear Local Disk Cache",
	"st_cache_cleared":      "Local disk cache cleared (posters kept)",
	"new_ua_prompt":         "New User-Agent: ",
	"servers_help":          "↑↓ Select  •  →/Enter Switch/Edit  •  e Edit Server  •  a Add  •  d Delete  •  ←/Esc Back",
	"login_edit_title":      "Edit Server",
	"login_edit_hint":       "(leave password blank to update alias or User-Agent only)",
	"login_add_title":       "Add Emby / Jellyfin Server (Persistent DeviceId)",
	"login_lbl_url":         "Server URL:",
	"login_lbl_user":        "Username:  ",
	"login_lbl_pass":        "Password:  ",
	"login_lbl_alias":       "Alias:     ",
	"login_lbl_ua":          "User-Agent:",
	"login_help":            "Tab/↑↓ Move  •  Enter Save/Sign In  •  Esc Back",
	"cfg_title":             "Playback: ",
	"cfg_no_source":         "No media sources available",
	"cfg_play_now":          "▶ Play Now",
	"cfg_play_now_hint":     "▸ ▶ Play Now  [→ / Enter]",
	"cfg_video":             "Source:  ",
	"cfg_audio":             "Audio:   ",
	"cfg_sub":               "Subtitle:",
	"cfg_interp":            "60fps:   ",
	"cfg_switch_hint":       "  [→ Cycle]",
	"cfg_default_audio":     "Default Audio",
	"cfg_default_sub":       "Default Subtitle",
	"cfg_sub_off":           "Off",
	"cfg_interp_oversample": "60fps Smooth (oversample)",
	"cfg_interp_mitchell":   "60fps Soft (mitchell)",
	"cfg_interp_off":        "Off (Native FPS)",
	"cfg_similar_btn":       "✦ More Like This",
	"cfg_similar_hint":      "▸ ✦ More Like This  [→ / m]",
	"cfg_similar_key":       "(press m)",
	"cfg_help":              "→ Play/Cycle  •  ↓ Source/Track/60fps/Similar  •  m Similar  •  ← Back  •  Enter Play",
	"playing_title":         "Now Playing: ",
	"playing_status":        "Status: ",
	"playing_hint1":         "MPV launched immediately; playback heartbeat syncs every 10s.",
	"next_up_title":         "Up Next",
	"next_up_countdown":     "Starting next episode in %ds...",
	"next_up_help":          "Enter / → Play Next Now  •  ← / Esc Cancel & Return",
	"st_checking_next":      "Episode finished, checking next episode...",
	"st_next_cancelled":     "Auto-play next episode cancelled",
	"playing_hint2":         "Close MPV to return; press Esc / q here to force stop if stalled.",
	"custom_year_prompt":    "Custom Year Range: ",
	"page_info":             "  Page %d/%d (%d items)",
	"back_hint":             "(← Back)",
	"lib_help":              "↓End Next Page • ←Prev Page • ↑Top Sort(↑Back) • o/O Sort • y/Y Year • g/G Genre • f Fav • → Open",
	"home_help":             "↑↓ Move (List↔Tabs↔Servers) • ←→ Switch/Nav • f Fav • Enter Play • s Settings • q Quit",
	"meta_orig":             "Original: ",
	"meta_year":             "Year: %d",
	"meta_played_count":     "Played %dx",
	"meta_played":           "Watched ✓",
	"meta_unplayed":         "%d unwatched",
	"no_overview":           "No overview available",
	"cli_desc":              "kage - Cross-platform terminal media client for Emby / Jellyfin (MPV + Heartbeat Sync)",
	"cli_usage":             "Usage:",
	"cli_cmd_run":           "  kage          Launch interactive TUI",
	"cli_cmd_login":         "  kage login    Add or sign in to a server",
	"cli_cmd_config":        "  kage config   Show config file path",
	"cli_cmd_version":       "  kage version  Show version",
	"tag_series":            "[Series]",
	"tag_boxset":            "[Collection]",
	"tag_external":          "[Ext]",
	"st_loading_resume":     "Loading resume list...",
	"st_loading_item":       "Loading %s...",
	"st_loading_seasons":    "Loading seasons...",
	"st_loading_episodes":   "Loading episodes...",
	"st_loading_similar":    "Loading similar titles...",
	"st_loading_genres":     "Loading genres...",
	"st_loading_config":     "Fetching sources, tracks, subtitles & cover...",
	"st_loading_page":       "Loading page %d/%d...",
	"st_first_page":         "Already on page 1",
	"st_last_page":          "Already on last page (%d/%d)",
	"st_similar_title":      "Similar: %s",
	"st_similar_count":      "%s (%d titles)",
	"st_resume_count":       "Resume: %d items",
	"st_search_count":       "Search results: %d items",
	"st_fav_count":          "Favorites: %d items",
	"st_episodes_count":     "%d episodes",
	"st_lib_page":           "%s: Page %d/%d (%d items)",
	"st_fav_updating":       "Updating favorite...",
	"st_fav_added":          "Favorited ♥ %s",
	"st_fav_removed":        "Unfavorited: %s",
	"st_fav_err":            "Failed to update favorite: %v",
	"st_genres_empty":       "No genres available in this library",
	"st_genres_count":       "%d genres  •  ↑↓ Select  •  →/Enter Apply  •  ←/Esc Cancel",
	"st_genres_err":         "Failed to load genres: %v",
	"st_genre_cleared":      "Genre filter cleared",
	"st_genre_filtering":    "Filtering by genre: %s",
	"st_year_filtering":     "Year filter: %s",
	"st_cfg_sources":        "%d source(s)  •  → Play  •  ↓ Source/Track/60fps  •  ← Back",
	"st_cfg_err":            "Failed to load playback info: %v",
	"st_cfg_no_sources":     "No playable media sources found",
	"st_cfg_refreshing":     "Refreshing sources & tracks...",
	"st_play_starting":      "Fetching stream & launching MPV...",
	"st_play_starting_cfg":  "Launching MPV & buffering...",
	"st_play_stopping":      "Stopping playback & syncing progress...",
	"st_play_done":          "Playback finished, progress synced",
	"st_play_completed":     "Completed, progress synced!",
	"st_auth_connecting":    "Connecting & authenticating...",
	"st_auth_ok":            "Signed in, loading libraries...",
	"st_srv_saved":          "Saved server: %s",
	"st_srv_updated":        "Updated server: %s",
	"st_srv_switched":       "Switched to %s, loading...",
	"st_srv_bar_hint":       "Server: %s  •  e Edit  •  ↓ Tabs",
	"st_srv_add_hint":       "Press Enter to add a new server",
	"st_srv_list_hint":      "%d server(s)  •  ↑↓ Select  •  →/Enter Switch  •  e Edit  •  a Add  •  d Delete",
	"st_srv_add_form":       "Enter server details and press Enter (blank alias shows URL)",
	"st_srv_edit_form":      "Edit server (leave password blank to keep current token)",
	"st_ua_saved":           "Global User-Agent saved: %s",
	"st_search_hint":        "Press ↓ or Enter to type search query",
	"st_searching":          "Searching: %s",
	"st_refreshing":         "Refreshing...",
	"mpv_not_found":         "mpv not found; please install mpv and ensure it is in PATH",
	"mpv_start_err":         "failed to start mpv: %w",
	"mpv_started":           "MPV launched, connecting & buffering...",
	"mpv_connecting":        "Connecting / waiting for redirect... (%ds)",
	"mpv_cached_dur":        "buffered %.1fs",
	"mpv_speed":             "speed %s",
	"mpv_first_frame_pct":   "Buffering first frame %.0f%% (%ds)%s",
	"mpv_first_frame":       "Connecting & loading first frame... (%ds)%s",
	"mpv_buffering":         "Buffering %.0f%%  [%s]%s",
	"mpv_paused":            "Paused  [%s]%s",
	"mpv_playing":           "Playing  [%s]%s",
	"mpv_stopped":           "Playback stopped & synced",
}
