package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/toSuite/kage/internal/i18n"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func (m *Model) syncPlayConfigTracks() {
	m.selectedAudioIdx = 0
	m.selectedSubIdx = 0
	if m.configPlayback == nil || len(m.configPlayback.MediaSources) == 0 {
		return
	}
	if m.selectedSourceIdx >= len(m.configPlayback.MediaSources) {
		m.selectedSourceIdx = 0
	}
	src := m.configPlayback.MediaSources[m.selectedSourceIdx]
	for i, a := range src.AudioStreams() {
		if a.IsDefault {
			m.selectedAudioIdx = i + 1
			break
		}
	}
	for i, s := range src.SubtitleStreams() {
		if s.IsDefault {
			m.selectedSubIdx = i + 2
			break
		}
	}
}

func (m Model) updatePlayConfig(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.configPlayback == nil || len(m.configPlayback.MediaSources) == 0 {
		m.mode = m.returnMode
		return m, nil
	}
	sources := m.configPlayback.MediaSources
	src := sources[m.selectedSourceIdx]
	audioCount := len(src.AudioStreams()) + 1  // 0=默认 + N 条音轨
	subCount := len(src.SubtitleStreams()) + 2 // 0=默认, 1=关闭字幕 + N 条字幕

	startPlayback := func() (tea.Model, tea.Cmd) {
		playCtx, cancel := context.WithCancel(context.Background())
		ch := make(chan string, 16)
		m.playCancel = cancel
		m.playStatusCh = ch
		m.playingItem = m.configItem
		m.mode = viewPlaying
		m.errMsg = ""
		m.statusMsg = i18n.T("st_play_starting_cfg")
		return m, tea.Batch(
			m.startPlayWithConfigCmd(playCtx, m.configItem, m.configPlayback, m.selectedSourceIdx, m.selectedAudioIdx, m.selectedSubIdx, ch),
			waitPlayStatus(ch),
		)
	}

	switch msg.String() {
	case "left", "h", "esc", "backspace", "q":
		if m.returnMode != 0 {
			m.mode = m.returnMode
		} else {
			m.mode = viewHome
		}
		m.errMsg = ""
		m.statusMsg = ""
		return m, nil
	case "up", "k":
		m.configRow = (m.configRow + 5) % 6
	case "down", "j":
		m.configRow = (m.configRow + 1) % 6
	case "m":
		m.similarTarget = m.configItem
		m.loading = true
		m.statusMsg = i18n.T("st_loading_similar")
		return m, m.loadSimilarCmd(m.configItem)
	case "right", "l":
		switch m.configRow {
		case 0:
			return startPlayback()
		case 1:
			m.selectedSourceIdx = (m.selectedSourceIdx + 1) % len(sources)
			m.syncPlayConfigTracks()
		case 2:
			m.selectedAudioIdx = (m.selectedAudioIdx + 1) % audioCount
		case 3:
			m.selectedSubIdx = (m.selectedSubIdx + 1) % subCount
		case 4:
			switch m.cfg.InterpolationMode {
			case "oversample":
				m.cfg.InterpolationMode = "mitchell"
			case "mitchell":
				m.cfg.InterpolationMode = "off"
			default:
				m.cfg.InterpolationMode = "oversample"
			}
			_ = m.cfg.Save()
		case 5:
			m.similarTarget = m.configItem
			m.loading = true
			m.statusMsg = i18n.T("st_loading_similar")
			return m, m.loadSimilarCmd(m.configItem)
		}
	case "r":
		m.client.ClearCache("playinfo")
		m.loading = true
		m.statusMsg = i18n.T("st_cfg_refreshing")
		return m, m.loadPlayConfigCmd(m.configItem)
	case "enter":
		if m.configRow == 5 {
			m.similarTarget = m.configItem
			m.loading = true
			m.statusMsg = i18n.T("st_loading_similar")
			return m, m.loadSimilarCmd(m.configItem)
		}
		return startPlayback()
	}
	return m, nil
}

func (m Model) viewPlayConfigScreen() string {
	var b strings.Builder
	b.WriteString(selectedStyle.Render(i18n.T("cfg_title")) + normalStyle.Render(m.configItem.DisplayTitle()) + "\n\n")

	if m.configPlayback == nil || len(m.configPlayback.MediaSources) == 0 {
		b.WriteString(dimStyle.Render(i18n.T("cfg_no_source")))
		return boxStyle.Render(b.String())
	}

	sources := m.configPlayback.MediaSources
	src := sources[m.selectedSourceIdx]
	audios := src.AudioStreams()
	subs := src.SubtitleStreams()

	srcLabel := fmt.Sprintf("(%d/%d) %s", m.selectedSourceIdx+1, len(sources), src.DisplayLabel())

	audioLabel := i18n.T("cfg_default_audio")
	if m.selectedAudioIdx > 0 && m.selectedAudioIdx <= len(audios) {
		audioLabel = fmt.Sprintf("(%d/%d) %s", m.selectedAudioIdx, len(audios), audios[m.selectedAudioIdx-1].Label())
	}

	subLabel := i18n.T("cfg_default_sub")
	if m.selectedSubIdx == 1 {
		subLabel = i18n.T("cfg_sub_off")
	} else if m.selectedSubIdx >= 2 && m.selectedSubIdx-2 < len(subs) {
		subLabel = fmt.Sprintf("(%d/%d) %s", m.selectedSubIdx-1, len(subs), subs[m.selectedSubIdx-2].Label())
	}

	interpLabel := i18n.T("cfg_interp_oversample")
	switch m.cfg.InterpolationMode {
	case "mitchell":
		interpLabel = i18n.T("cfg_interp_mitchell")
	case "off":
		interpLabel = i18n.T("cfg_interp_off")
	}

	if m.configRow == 0 {
		b.WriteString(selectedStyle.Render(i18n.T("cfg_play_now_hint")) + "\n\n")
	} else {
		b.WriteString("  " + normalStyle.Render(i18n.T("cfg_play_now")) + "\n\n")
	}

	rows := []struct {
		name string
		val  string
	}{
		{i18n.T("cfg_video"), srcLabel},
		{i18n.T("cfg_audio"), audioLabel},
		{i18n.T("cfg_sub"), subLabel},
		{i18n.T("cfg_interp"), interpLabel},
	}

	for i, row := range rows {
		rowIdx := i + 1
		if rowIdx == m.configRow {
			b.WriteString(selectedStyle.Render("▸ "+row.name) + "  " + normalStyle.Render(row.val+i18n.T("cfg_switch_hint")) + "\n")
		} else {
			b.WriteString("  " + dimStyle.Render(row.name) + "  " + normalStyle.Render(row.val) + "\n")
		}
	}

	if m.configRow == 5 {
		b.WriteString(selectedStyle.Render(i18n.T("cfg_similar_hint")) + "\n")
	} else {
		b.WriteString("  " + normalStyle.Render(i18n.T("cfg_similar_btn")) + "  " + dimStyle.Render(i18n.T("cfg_similar_key")) + "\n")
	}

	if detail := m.viewItemDetailPlain(m.configItem); detail != "" {
		b.WriteString("\n" + detail + "\n")
	}

	b.WriteString("\n" + dimStyle.Render(i18n.T("cfg_help")))

	hasCover := m.configCover != "" && m.configCoverSixel
	coverCols := 24
	coverRows := 16
	if hasCover && m.configCoverW > 0 && m.configCoverH > 0 {
		coverCols = (m.configCoverW+9)/10 + 2
		coverRows = (m.configCoverH + 20) / 21
		if coverCols < 14 {
			coverCols = 14
		}
		if coverRows < 8 {
			coverRows = 8
		}
	}

	rightWidth := m.width - 4
	if hasCover {
		rightWidth = m.width - coverCols - 8
	}
	if rightWidth < 46 {
		rightWidth = 46
	}
	if rightWidth > 96 {
		rightWidth = 96
	}
	rightPanel := boxStyle.Width(rightWidth).Render(b.String())

	if hasCover {
		coverPanel := boxStyle.Width(coverCols).Height(coverRows).Render("")
		return lipgloss.JoinHorizontal(lipgloss.Top, coverPanel, "  ", rightPanel)
	}
	return rightPanel
}

func (m Model) viewPlayingScreen() string {
	var b strings.Builder
	b.WriteString(selectedStyle.Render(i18n.T("playing_title")) + normalStyle.Render(m.playingItem.DisplayTitle()) + "\n\n")
	if m.statusMsg != "" {
		b.WriteString(normalStyle.Render(i18n.T("playing_status")+m.statusMsg) + "\n\n")
	}
	b.WriteString(dimStyle.Render(i18n.T("playing_hint1")) + "\n")
	b.WriteString(dimStyle.Render(i18n.T("playing_hint2")) + "\n")
	return boxStyle.Render(b.String())
}

func (m Model) viewNextUpScreen() string {
	var b strings.Builder
	b.WriteString(selectedStyle.Render("▶ "+i18n.T("next_up_title")) + "\n\n")
	if m.nextUpItem != nil {
		b.WriteString(normalStyle.Render(m.nextUpItem.DisplayTitle()) + "\n")
		if ov := strings.TrimSpace(m.nextUpItem.Overview); ov != "" {
			b.WriteString("\n" + dimStyle.Render(truncateWidth(strings.ReplaceAll(ov, "\n", " "), 78)) + "\n")
		}
	}
	b.WriteString("\n" + ratingStyle.Render(i18n.Tf("next_up_countdown", m.nextUpCountdown)) + "\n\n")
	b.WriteString(dimStyle.Render(i18n.T("next_up_help")))
	return boxStyle.Render(b.String())
}
