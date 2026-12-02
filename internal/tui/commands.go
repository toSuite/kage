package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/toSuite/kage/internal/config"
	"github.com/toSuite/kage/internal/emby"
	"github.com/toSuite/kage/internal/i18n"
	"github.com/toSuite/kage/internal/player"

	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) loadResumeCmd() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.GetResumeItems(ctx, 30)
		return itemsLoadedMsg{target: viewHome, tab: tabResume, items: items, err: err}
	}
}

func (m Model) loadLibrariesCmd() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.GetLibraries(ctx)
		return itemsLoadedMsg{target: viewHome, tab: tabLibraries, items: items, err: err}
	}
}

func (m Model) loadFavoritesCmd() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.GetFavoriteItems(ctx, 100)
		return itemsLoadedMsg{target: viewHome, tab: tabFavorites, items: items, err: err}
	}
}

func (m Model) toggleFavoriteCmd(item emby.Item) tea.Cmd {
	client := m.client
	nextFav := !item.UserData.IsFavorite
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := client.SetFavorite(ctx, item.ID, nextFav)
		return favoriteToggledMsg{
			itemID:     item.ID,
			title:      item.DisplayTitle(),
			isFavorite: nextFav,
			err:        err,
		}
	}
}

func (m Model) searchCmd(kw string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.Search(ctx, kw, 40)
		return itemsLoadedMsg{target: viewHome, tab: tabSearch, items: items, err: err}
	}
}

func (m Model) loadLibraryItemsCmd(lib emby.Item) tea.Cmd {
	client := m.client
	sortOpt := libSortOptions[m.libSortIdx%len(libSortOptions)]
	order := "Descending"
	if !m.libSortDesc {
		order = "Ascending"
	}
	pageSize := m.libPageSize
	if pageSize <= 0 {
		pageSize = 50
	}
	startIdx := m.libPage * pageSize

	var minDate, maxDate string
	if m.libMinYear > 0 {
		minDate = fmt.Sprintf("%04d-01-01", m.libMinYear)
	}
	if m.libMaxYear > 0 {
		maxDate = fmt.Sprintf("%04d-12-31", m.libMaxYear)
	}

	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := client.GetLibraryItemsPage(ctx, emby.LibraryQueryOptions{
			ParentID:        lib.ID,
			SortBy:          sortOpt.sortBy,
			SortOrder:       order,
			StartIndex:      startIdx,
			Limit:           pageSize,
			MinPremiereDate: minDate,
			MaxPremiereDate: maxDate,
			Genre:           m.libGenre,
		})
		if err != nil {
			return itemsLoadedMsg{target: viewLibraryItems, title: lib.Name, err: err}
		}
		return itemsLoadedMsg{
			target:     viewLibraryItems,
			items:      res.Items,
			totalCount: res.TotalRecordCount,
			title:      lib.Name,
		}
	}
}

func (m Model) loadGenresCmd(libraryID string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.GetGenres(ctx, libraryID)
		if err != nil {
			return genresLoadedMsg{libraryID: libraryID, err: err}
		}
		genres := make([]string, 0, len(items))
		for _, it := range items {
			if strings.TrimSpace(it.Name) != "" {
				genres = append(genres, strings.TrimSpace(it.Name))
			}
		}
		return genresLoadedMsg{libraryID: libraryID, genres: genres}
	}
}

func (m Model) loadSeasonsCmd(series emby.Item) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.GetSeasons(ctx, series.ID)
		return itemsLoadedMsg{target: viewSeasons, items: items, title: series.Name, err: err}
	}
}

func (m Model) loadEpisodesCmd(series emby.Item, season emby.Item) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.GetEpisodes(ctx, series.ID, season.ID)
		return itemsLoadedMsg{target: viewEpisodes, items: items, title: series.Name + " / " + season.Name, err: err}
	}
}

func (m Model) loadSimilarCmd(item emby.Item) tea.Cmd {
	client := m.client
	targetID := item.ID
	label := item.Name
	if item.Type == "Episode" && item.SeriesID != "" {
		targetID = item.SeriesID
		if item.SeriesName != "" {
			label = item.SeriesName
		}
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		items, err := client.GetSimilarItems(ctx, targetID, 24)
		return itemsLoadedMsg{target: viewSimilar, items: items, title: i18n.Tf("st_similar_title", label), err: err}
	}
}

func (m Model) loginCmd() tea.Cmd {
	urlStr := strings.TrimSpace(m.loginInputs[0].Value())
	user := strings.TrimSpace(m.loginInputs[1].Value())
	pass := m.loginInputs[2].Value()
	alias := strings.TrimSpace(m.loginInputs[3].Value())
	customUA := strings.TrimSpace(m.loginInputs[4].Value())
	cfg := m.cfg
	editIdx := m.editingServerIdx

	return func() tea.Msg {
		if urlStr == "" || user == "" {
			return loginDoneMsg{err: fmt.Errorf("服务器地址和用户名不能为空")}
		}
		if !strings.HasPrefix(urlStr, "http://") && !strings.HasPrefix(urlStr, "https://") {
			urlStr = "https://" + urlStr
		}
		urlStr = strings.TrimRight(urlStr, "/")

		// Edit mode: if password is blank and URL/Username unchanged, keep existing token without re-authenticating
		if editIdx >= 0 && editIdx < len(cfg.Servers) {
			existing := cfg.Servers[editIdx]
			if pass == "" && existing.URL == urlStr && existing.Username == user && existing.Token != "" {
				updated := existing
				updated.Name = alias
				updated.UserAgent = customUA
				cfg.UpdateServerAt(editIdx, updated)
				if err := cfg.Save(); err != nil {
					return loginDoneMsg{err: fmt.Errorf("保存服务器设置失败: %w", err)}
				}
				return loginDoneMsg{srv: updated}
			}
			tmpSrv := existing
			tmpSrv.Name = alias
			tmpSrv.URL = urlStr
			tmpSrv.Username = user
			tmpSrv.UserAgent = customUA
			client := emby.NewClient(cfg, &tmpSrv)
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()
			res, err := client.AuthenticateByName(ctx, user, pass)
			if err != nil {
				return loginDoneMsg{err: err}
			}
			tmpSrv.Token = res.AccessToken
			tmpSrv.UserID = res.User.ID
			tmpSrv.ServerID = res.ServerID
			cfg.UpdateServerAt(editIdx, tmpSrv)
			if err := cfg.Save(); err != nil {
				return loginDoneMsg{err: fmt.Errorf("登录成功但保存配置失败: %w", err)}
			}
			return loginDoneMsg{srv: tmpSrv}
		}

		// Add new server mode (if first-time setup and user provided a custom UA, also persist as global default)
		if len(cfg.Servers) == 0 && customUA != "" {
			cfg.UserAgent = customUA
		}
		tmpSrv := config.ServerConfig{
			Name:      alias,
			URL:       urlStr,
			Username:  user,
			UserAgent: customUA,
		}
		client := emby.NewClient(cfg, &tmpSrv)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		res, err := client.AuthenticateByName(ctx, user, pass)
		if err != nil {
			return loginDoneMsg{err: err}
		}
		tmpSrv.Token = res.AccessToken
		tmpSrv.UserID = res.User.ID
		tmpSrv.ServerID = res.ServerID
		cfg.UpsertServer(tmpSrv)
		if err := cfg.Save(); err != nil {
			return loginDoneMsg{err: fmt.Errorf("登录成功但保存配置失败: %w", err)}
		}
		return loginDoneMsg{srv: tmpSrv}
	}
}

func waitPlayStatus(ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return nil
		}
		return statusTickMsg(msg)
	}
}

func (m Model) loadNextEpisodeCmd(current emby.Item) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		next, err := client.GetNextEpisode(ctx, current)
		return nextEpisodeLoadedMsg{prev: current, next: next, err: err}
	}
}

func nextUpTickCmd(seq int) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg {
		return nextUpTickMsg{seq: seq}
	})
}

func (m Model) loadPlayConfigCmd(item emby.Item) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		info, err := client.GetPlaybackInfoCached(ctx, item.ID)
		return playbackInfoLoadedMsg{item: item, info: info, err: err}
	}
}

func (m Model) loadCoverCmd(item emby.Item) tea.Cmd {
	client := m.client
	useSixel := SupportsSixel()
	return func() tea.Msg {
		if !useSixel {
			// Avoid ugly low-res mosaic blocks on terminals that do not support Sixel graphics
			return coverLoadedMsg{itemID: item.ID, err: fmt.Errorf("terminal does not support sixel")}
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		data, err := client.FetchPrimaryImage(ctx, item)
		if err != nil {
			return coverLoadedMsg{itemID: item.ID, err: err}
		}
		art, pw, ph, err := RenderCoverSixel(data, 260, 320)
		return coverLoadedMsg{itemID: item.ID, art: art, pxW: pw, pxH: ph, isSixel: true, err: err}
	}
}

func (m Model) startPlayWithConfigCmd(ctx context.Context, item emby.Item, cachedInfo *emby.PlaybackInfoResponse, srcIdx, audioIdx, subIdx int, statusCh chan string) tea.Cmd {
	client := m.client
	cfg := m.cfg
	return func() tea.Msg {
		defer close(statusCh)
		// Preserve user's chosen MediaSource ID from cached metadata, then fetch a fresh PlaySessionId & stream URL
		var preferredSourceID string
		if cachedInfo != nil && srcIdx >= 0 && srcIdx < len(cachedInfo.MediaSources) {
			preferredSourceID = cachedInfo.MediaSources[srcIdx].ID
		}
		info, err := client.GetPlaybackInfo(ctx, item.ID)
		if err != nil {
			return playFinishedMsg{item: item, err: fmt.Errorf("获取播放地址失败: %w", err)}
		}
		if len(info.MediaSources) == 0 {
			return playFinishedMsg{item: item, err: fmt.Errorf("服务器未返回可用媒体源")}
		}
		resolvedIdx := 0
		if preferredSourceID != "" {
			for i, ms := range info.MediaSources {
				if ms.ID == preferredSourceID {
					resolvedIdx = i
					break
				}
			}
		} else if srcIdx >= 0 && srcIdx < len(info.MediaSources) {
			resolvedIdx = srcIdx
		}
		src := info.MediaSources[resolvedIdx]
		streamURL := client.BuildStreamURL(item.ID, src, info.PlaySessionID)

		var audioID int
		audios := src.AudioStreams()
		if audioIdx > 0 && audioIdx <= len(audios) {
			audioID = src.MPVAudioID(audios[audioIdx-1])
		}

		var subID int
		var extSubURL string
		subs := src.SubtitleStreams()
		if subIdx == 1 {
			subID = -1 // disable subtitles
		} else if subIdx >= 2 && subIdx-2 < len(subs) {
			chosenSub := subs[subIdx-2]
			if chosenSub.IsExternal {
				extSubURL = client.BuildSubtitleURL(item.ID, src.ID, chosenSub)
			} else {
				subID = src.MPVSubtitleID(chosenSub)
			}
		}

		res, err := player.PlayAndTrack(ctx, client, player.PlayOptions{
			MPVPath:           cfg.MPVPath,
			ExtraArgs:         cfg.MPVExtraArgs,
			StreamURL:         streamURL,
			Title:             item.DisplayTitle(),
			UserAgent:         client.UserAgent,
			StartTicks:        item.UserData.PlaybackPositionTicks,
			RunTimeTicks:      item.RunTimeTicks,
			ItemID:            item.ID,
			MediaSourceID:     src.ID,
			PlaySessionID:     info.PlaySessionID,
			HeartbeatSec:      cfg.HeartbeatSec,
			InterpolationMode: cfg.InterpolationMode,
			AudioTrackID:      audioID,
			SubtitleTrackID:   subID,
			ExternalSubURL:    extSubURL,
			OnStatus: func(s string) {
				select {
				case statusCh <- s:
				default:
				}
			},
		})
		return playFinishedMsg{item: item, result: res, err: err}
	}
}

func (m Model) startPlayCmd(ctx context.Context, item emby.Item, statusCh chan string) tea.Cmd {
	return m.startPlayWithConfigCmd(ctx, item, nil, 0, 0, 0, statusCh)
}
