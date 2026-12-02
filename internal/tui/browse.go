package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/toSuite/kage/internal/config"
	"github.com/toSuite/kage/internal/emby"
	"github.com/toSuite/kage/internal/i18n"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type libSortOption struct {
	labelKey string
	sortBy   string
}

var libSortOptions = []libSortOption{
	{labelKey: "sort_date_added", sortBy: "DateCreated,SortName"},
	{labelKey: "sort_year", sortBy: "PremiereDate,ProductionYear,SortName"},
	{labelKey: "sort_rating", sortBy: "CommunityRating,SortName"},
	{labelKey: "sort_name", sortBy: "SortName"},
	{labelKey: "sort_random", sortBy: "Random"},
}

func (m Model) libTotalPages() int {
	if m.libPageSize <= 0 {
		return 1
	}
	if m.libTotalCount <= 0 {
		return 1
	}
	return (m.libTotalCount + m.libPageSize - 1) / m.libPageSize
}

type yearPreset struct {
	label string
	min   int
	max   int
}

var yearPresets = []yearPreset{
	{label: "全部", min: 0, max: 0},
	{label: "近3年", min: time.Now().Year() - 2, max: time.Now().Year()},
	{label: "2020s", min: 2020, max: time.Now().Year()},
	{label: "2010s", min: 2010, max: 2019},
	{label: "2000s", min: 2000, max: 2009},
	{label: "1990s", min: 1990, max: 1999},
	{label: "≤1989", min: 0, max: 1989},
}

func parseYearRange(raw string) (int, int, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, 0, nil
	}
	if strings.Contains(s, "-") {
		parts := strings.SplitN(s, "-", 2)
		left := strings.TrimSpace(parts[0])
		right := strings.TrimSpace(parts[1])
		var minY, maxY int
		var err error
		if left != "" {
			minY, err = strconv.Atoi(left)
			if err != nil || minY < 1880 || minY > 2100 {
				return 0, 0, fmt.Errorf("起始年份无效: %s", left)
			}
		}
		if right != "" {
			maxY, err = strconv.Atoi(right)
			if err != nil || maxY < 1880 || maxY > 2100 {
				return 0, 0, fmt.Errorf("结束年份无效: %s", right)
			}
		}
		if minY > 0 && maxY > 0 && minY > maxY {
			minY, maxY = maxY, minY
		}
		return minY, maxY, nil
	}
	y, err := strconv.Atoi(s)
	if err != nil || y < 1880 || y > 2100 {
		return 0, 0, fmt.Errorf("年份格式无效，请输入如 1995-2005 / 2020- / -1999 / 2024")
	}
	return y, y, nil
}

func (m Model) yearRangeLabel() string {
	switch {
	case m.libMinYear == 0 && m.libMaxYear == 0:
		return i18n.T("year_all")
	case m.libMinYear > 0 && m.libMaxYear == m.libMinYear:
		return fmt.Sprintf("%d", m.libMinYear)
	case m.libMinYear > 0 && m.libMaxYear > 0:
		return fmt.Sprintf("%d-%d", m.libMinYear, m.libMaxYear)
	case m.libMinYear > 0:
		return fmt.Sprintf("≥%d", m.libMinYear)
	default:
		return fmt.Sprintf("≤%d", m.libMaxYear)
	}
}

func (m Model) updateSearchInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.searchInput.Blur()
		m.focus = focusTabs
		return m, nil
	case "up":
		m.searchInput.Blur()
		m.focus = focusTabs
		return m, nil
	case "down":
		if len(m.searchItems) > 0 {
			m.searchInput.Blur()
			m.focus = focusList
		}
		return m, nil
	case "enter":
		kw := strings.TrimSpace(m.searchInput.Value())
		m.searchInput.Blur()
		m.focus = focusList
		if kw == "" {
			return m, nil
		}
		m.loading = true
		m.statusMsg = i18n.Tf("st_searching", kw)
		return m, m.searchCmd(kw)
	}
	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	return m, cmd
}

func (m *Model) scheduleLibraryReload() tea.Cmd {
	m.libReqSeq++
	seq := m.libReqSeq
	m.statusMsg = fmt.Sprintf("%s · %s: %s ...", i18n.T(libSortOptions[m.libSortIdx].labelKey), i18n.T("year_label"), m.yearRangeLabel())
	return tea.Tick(300*time.Millisecond, func(time.Time) tea.Msg {
		return debouncedLibLoadMsg{seq: seq}
	})
}

func (m *Model) saveCurrentLibraryFilter() {
	if m.srv == nil || m.activeLibrary.ID == "" {
		return
	}
	m.cfg.SetLibraryFilter(m.srv.DisplayName(), m.activeLibrary.ID, config.LibraryFilter{
		SortIdx:  m.libSortIdx,
		SortDesc: m.libSortDesc,
		MinYear:  m.libMinYear,
		MaxYear:  m.libMaxYear,
		Genre:    m.libGenre,
	})
	_ = m.cfg.Save()
}

func (m *Model) loadSavedLibraryFilter(libraryID string) {
	m.libSortIdx = 0
	m.libSortDesc = true
	m.libMinYear = 0
	m.libMaxYear = 0
	m.libYearIdx = 0
	m.libGenre = ""
	if m.srv == nil || libraryID == "" {
		return
	}
	if f, ok := m.cfg.GetLibraryFilter(m.srv.DisplayName(), libraryID); ok {
		if f.SortIdx >= 0 && f.SortIdx < len(libSortOptions) {
			m.libSortIdx = f.SortIdx
		}
		m.libSortDesc = f.SortDesc
		m.libMinYear = f.MinYear
		m.libMaxYear = f.MaxYear
		m.libGenre = f.Genre
		for i, p := range yearPresets {
			if p.min == f.MinYear && p.max == f.MaxYear {
				m.libYearIdx = i
				break
			}
		}
	}
}

func (m Model) updateYearInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.editingYear = false
		m.yearInput.Blur()
		m.errMsg = ""
		return m, nil
	case "enter":
		minY, maxY, err := parseYearRange(m.yearInput.Value())
		if err != nil {
			m.errMsg = err.Error()
			return m, nil
		}
		m.editingYear = false
		m.yearInput.Blur()
		m.errMsg = ""
		m.libMinYear = minY
		m.libMaxYear = maxY
		m.libYearIdx = 0
		m.libPage = 0
		m.saveCurrentLibraryFilter()
		m.loading = true
		m.statusMsg = i18n.Tf("st_year_filtering", m.yearRangeLabel())
		return m, m.loadLibraryItemsCmd(m.activeLibrary)
	}
	var cmd tea.Cmd
	m.yearInput, cmd = m.yearInput.Update(msg)
	return m, cmd
}

func (m Model) updateNavigation(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	items := m.currentItems()

	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "s":
		m.openServerList()
		return m, nil
	case "e":
		if m.mode == viewHome && m.focus == focusServers && m.serverCursor < len(m.cfg.Servers) {
			return m, m.openEditServerLogin(m.serverCursor, viewHome)
		}
		return m, nil
	case "[":
		if m.mode == viewLibraryItems {
			return m.changeLibraryPage(-1)
		}
		if len(m.cfg.Servers) > 1 {
			return m.cycleServer(-1)
		}
		return m, nil
	case "]":
		if m.mode == viewLibraryItems {
			return m.changeLibraryPage(1)
		}
		if len(m.cfg.Servers) > 1 {
			return m.cycleServer(1)
		}
		return m, nil
	case "pgup", ",":
		if m.mode == viewLibraryItems {
			return m.changeLibraryPage(-1)
		}
		return m, nil
	case "pgdown", ".":
		if m.mode == viewLibraryItems {
			return m.changeLibraryPage(1)
		}
		return m, nil
	case "o":
		if m.mode == viewLibraryItems {
			m.libSortIdx = (m.libSortIdx + 1) % len(libSortOptions)
			m.libPage = 0
			m.saveCurrentLibraryFilter()
			return m, m.scheduleLibraryReload()
		}
		return m, nil
	case "O":
		if m.mode == viewLibraryItems {
			m.libSortDesc = !m.libSortDesc
			m.libPage = 0
			m.saveCurrentLibraryFilter()
			return m, m.scheduleLibraryReload()
		}
		return m, nil
	case "y":
		if m.mode == viewLibraryItems {
			m.libYearIdx = (m.libYearIdx + 1) % len(yearPresets)
			p := yearPresets[m.libYearIdx]
			m.libMinYear = p.min
			m.libMaxYear = p.max
			m.libPage = 0
			m.saveCurrentLibraryFilter()
			return m, m.scheduleLibraryReload()
		}
		return m, nil
	case "Y":
		if m.mode == viewLibraryItems {
			m.editingYear = true
			m.errMsg = ""
			cur := ""
			if m.libMinYear > 0 && m.libMaxYear > 0 {
				if m.libMinYear == m.libMaxYear {
					cur = fmt.Sprintf("%d", m.libMinYear)
				} else {
					cur = fmt.Sprintf("%d-%d", m.libMinYear, m.libMaxYear)
				}
			} else if m.libMinYear > 0 {
				cur = fmt.Sprintf("%d-", m.libMinYear)
			} else if m.libMaxYear > 0 {
				cur = fmt.Sprintf("-%d", m.libMaxYear)
			}
			m.yearInput.SetValue(cur)
			m.yearInput.Focus()
			return m, textinput.Blink
		}
		return m, nil
	case "g":
		if m.mode == viewLibraryItems {
			m.loading = true
			m.statusMsg = i18n.T("st_loading_genres")
			return m, m.loadGenresCmd(m.activeLibrary.ID)
		}
		return m, nil
	case "G":
		if m.mode == viewLibraryItems && m.libGenre != "" {
			m.libGenre = ""
			m.libPage = 0
			m.saveCurrentLibraryFilter()
			m.loading = true
			m.statusMsg = i18n.T("st_genre_cleared")
			return m, m.loadLibraryItemsCmd(m.activeLibrary)
		}
		return m, nil
	case "1":
		m.mode = viewHome
		m.tab = tabResume
		m.focus = focusList
		m.resetCursor()
		return m, m.loadResumeCmd()
	case "2":
		m.mode = viewHome
		m.tab = tabLibraries
		m.focus = focusList
		m.resetCursor()
		return m, m.loadLibrariesCmd()
	case "3", "/":
		m.mode = viewHome
		m.tab = tabSearch
		m.focus = focusList
		m.searchInput.Focus()
		return m, textinput.Blink
	case "4":
		m.mode = viewHome
		m.tab = tabFavorites
		m.focus = focusList
		m.resetCursor()
		m.loading = true
		return m, m.loadFavoritesCmd()
	case "f":
		if m.mode == viewHome && (m.focus != focusList || m.tab == tabLibraries) {
			return m, nil
		}
		if m.mode == viewLibraryItems && m.libFocusSort {
			return m, nil
		}
		if len(items) > 0 && m.cursor >= 0 && m.cursor < len(items) {
			chosen := items[m.cursor]
			m.statusMsg = i18n.T("st_fav_updating")
			return m, m.toggleFavoriteCmd(chosen)
		}
		return m, nil
	case "r":
		m.loading = true
		if m.mode == viewHome {
			if m.tab == tabResume {
				m.client.ClearCache("resume")
				m.statusMsg = i18n.T("st_refreshing")
				return m, m.loadResumeCmd()
			}
			if m.tab == tabLibraries {
				m.client.ClearCache("views")
				m.statusMsg = i18n.T("st_refreshing")
				return m, m.loadLibrariesCmd()
			}
			if m.tab == tabFavorites {
				m.client.ClearCache("favorites")
				m.statusMsg = i18n.T("st_refreshing")
				return m, m.loadFavoritesCmd()
			}
		}
		if m.mode == viewLibraryItems {
			m.client.ClearCache("libpage")
			m.statusMsg = i18n.T("st_refreshing")
			return m, m.loadLibraryItemsCmd(m.activeLibrary)
		}
		if m.mode == viewSeasons {
			m.client.ClearCache("seasons")
			return m, m.loadSeasonsCmd(m.activeSeries)
		}
		if m.mode == viewEpisodes {
			m.client.ClearCache("episodes")
			return m, m.loadEpisodesCmd(m.activeSeries, m.activeSeason)
		}
		if m.mode == viewSimilar {
			m.client.ClearCache("similar")
			m.statusMsg = i18n.T("st_refreshing")
			return m, m.loadSimilarCmd(m.similarTarget)
		}
		return m, nil
	case "up", "k":
		if m.mode == viewLibraryItems {
			if m.libFocusSort {
				// Pressing ↑ from sort bar goes back to library category selection
				m.libFocusSort = false
				m.mode = viewHome
				m.focus = focusList
				m.cursor = m.homeCursor
				m.scrollOffset = m.homeScroll
				return m, nil
			}
			if m.cursor > 0 {
				m.cursor--
				m.adjustScroll()
			} else {
				m.libFocusSort = true
			}
			return m, nil
		}
		if m.mode == viewHome {
			switch m.focus {
			case focusList:
				if m.cursor > 0 {
					m.cursor--
					m.adjustScroll()
				} else {
					m.focus = focusTabs
				}
				return m, nil
			case focusTabs:
				m.focus = focusServers
				m.syncServerBarCursor()
				return m, nil
			case focusServers:
				return m, nil
			}
		}
		if m.cursor > 0 {
			m.cursor--
			m.adjustScroll()
		}
	case "down", "j":
		if m.mode == viewLibraryItems {
			if m.libFocusSort {
				m.libFocusSort = false
				return m, nil
			}
			if m.cursor < len(items)-1 {
				m.cursor++
				m.adjustScroll()
				return m, nil
			}
			// At bottom of current page: auto-advance to next page (cursor resets to top on load)
			if len(items) > 0 && m.libPage+1 < m.libTotalPages() {
				return m.changeLibraryPage(1)
			}
			return m, nil
		}
		if m.mode == viewHome {
			switch m.focus {
			case focusServers:
				m.focus = focusTabs
				return m, nil
			case focusTabs:
				if m.tab == tabSearch && len(m.searchItems) == 0 {
					m.focus = focusList
					m.searchInput.Focus()
					return m, textinput.Blink
				}
				m.focus = focusList
				return m, nil
			case focusList:
				if m.cursor < len(items)-1 {
					m.cursor++
					m.adjustScroll()
				}
				return m, nil
			}
		}
		if m.cursor < len(items)-1 {
			m.cursor++
			m.adjustScroll()
		}
	case "left", "h", "esc", "backspace":
		if m.mode == viewLibraryItems {
			if m.libFocusSort && (msg.String() == "left" || msg.String() == "h") {
				m.libSortIdx = (m.libSortIdx - 1 + len(libSortOptions)) % len(libSortOptions)
				m.libPage = 0
				m.saveCurrentLibraryFilter()
				return m, m.scheduleLibraryReload()
			}
			// In library list: pressing ← on page > 1 goes to previous page (cursor to top)
			if !m.libFocusSort && (msg.String() == "left" || msg.String() == "h") && m.libPage > 0 {
				return m.changeLibraryPage(-1)
			}
			m.libFocusSort = false
			m.mode = viewHome
			m.focus = focusList
			m.cursor = m.homeCursor
			m.scrollOffset = m.homeScroll
			return m, nil
		}
		if m.mode == viewHome {
			switch m.focus {
			case focusServers:
				if msg.String() == "left" || msg.String() == "h" {
					return m.moveServerBar(-1)
				}
				m.focus = focusTabs
				return m, nil
			case focusTabs:
				if msg.String() == "left" || msg.String() == "h" {
					return m.moveHomeTab(-1)
				}
				m.focus = focusList
				return m, nil
			case focusList:
				if msg.String() == "left" || msg.String() == "h" {
					m.focus = focusTabs
				}
				return m, nil
			}
		}
		switch m.mode {
		case viewEpisodes:
			if len(m.seasons) > 1 {
				m.mode = viewSeasons
				m.subTitle = m.activeSeries.Name
				m.cursor = m.seasonCursor
				m.scrollOffset = m.seasonScroll
			} else {
				m.returnFromSeries()
			}
		case viewSeasons:
			m.returnFromSeries()
		case viewSimilar:
			if m.configPlayback != nil {
				m.mode = viewPlayConfig
			} else {
				m.mode = viewHome
				m.focus = focusList
			}
		case viewLibraryItems:
			m.libFocusSort = false
			m.mode = viewHome
			m.focus = focusList
			m.cursor = m.homeCursor
			m.scrollOffset = m.homeScroll
		}
	case "right", "l":
		if m.mode == viewLibraryItems && m.libFocusSort {
			m.libSortIdx = (m.libSortIdx + 1) % len(libSortOptions)
			m.libPage = 0
			m.saveCurrentLibraryFilter()
			return m, m.scheduleLibraryReload()
		}
		if m.mode == viewHome {
			switch m.focus {
			case focusServers:
				return m.moveServerBar(1)
			case focusTabs:
				return m.moveHomeTab(1)
			}
		}
		if m.loading || len(items) == 0 || m.cursor >= len(items) {
			return m, nil
		}
		chosen := items[m.cursor]
		if m.isPlayableItem(chosen) {
			m.returnMode = m.mode
			m.configCover = ""
			m.configCoverItemID = chosen.ID
			m.loading = true
			m.errMsg = ""
			m.statusMsg = i18n.T("st_loading_config")
			return m, tea.Batch(m.loadPlayConfigCmd(chosen), m.loadCoverCmd(chosen))
		}
		return m.activateItem(chosen)
	case "enter":
		if m.mode == viewLibraryItems && m.libFocusSort {
			m.libSortDesc = !m.libSortDesc
			m.libPage = 0
			m.saveCurrentLibraryFilter()
			return m, m.scheduleLibraryReload()
		}
		if m.mode == viewHome {
			switch m.focus {
			case focusServers:
				if m.serverCursor == len(m.cfg.Servers) {
					return m, m.openAddServerLogin()
				}
				if m.serverCursor < len(m.cfg.Servers) {
					chosen := m.cfg.Servers[m.serverCursor]
					if m.srv == nil || m.srv.Name != chosen.Name {
						return m.switchToServerKeepFocus(chosen, focusList)
					}
					m.focus = focusList
				}
				return m, nil
			case focusTabs:
				if m.tab == tabSearch {
					m.focus = focusList
					m.searchInput.Focus()
					return m, textinput.Blink
				}
				m.focus = focusList
				return m, nil
			}
		}
		if len(items) == 0 || m.cursor >= len(items) {
			return m, nil
		}
		chosen := items[m.cursor]
		return m.activateItem(chosen)
	}
	return m, nil
}

func (m Model) changeLibraryPage(delta int) (tea.Model, tea.Cmd) {
	// In-flight guard: ignore repeated key repeats while a page request is already running
	if m.loading {
		return m, nil
	}
	totalPages := m.libTotalPages()
	nextPage := m.libPage + delta
	if nextPage < 0 {
		m.statusMsg = i18n.T("st_first_page")
		return m, nil
	}
	if nextPage >= totalPages {
		m.statusMsg = i18n.Tf("st_last_page", totalPages, totalPages)
		return m, nil
	}
	m.libPage = nextPage
	m.loading = true
	m.statusMsg = i18n.Tf("st_loading_page", m.libPage+1, totalPages)
	return m, m.loadLibraryItemsCmd(m.activeLibrary)
}

func (m *Model) updateItemFavoriteLocal(itemID string, fav bool) {
	lists := []*[]emby.Item{&m.resumeItems, &m.searchItems, &m.favoriteItems, &m.subItems, &m.seasons, &m.episodes, &m.similarItems}
	for _, lp := range lists {
		for i := range *lp {
			if (*lp)[i].ID == itemID {
				(*lp)[i].UserData.IsFavorite = fav
			}
		}
	}
}

func (m Model) moveHomeTab(delta int) (tea.Model, tea.Cmd) {
	next := (int(m.tab) + delta + 4) % 4
	m.tab = homeTab(next)
	m.resetCursor()
	switch m.tab {
	case tabResume:
		return m, m.loadResumeCmd()
	case tabLibraries:
		return m, m.loadLibrariesCmd()
	case tabSearch:
		m.statusMsg = i18n.T("st_search_hint")
		return m, nil
	case tabFavorites:
		m.loading = true
		return m, m.loadFavoritesCmd()
	}
	return m, nil
}

func (m Model) updateGenrePicker(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	total := len(m.libGenres) + 1 // 0 = 全部类型
	vh := m.height - 10
	if vh < 8 {
		vh = 8
	}
	adjust := func() {
		if m.genreCursor < m.genreScroll {
			m.genreScroll = m.genreCursor
		}
		if m.genreCursor >= m.genreScroll+vh {
			m.genreScroll = m.genreCursor - vh + 1
		}
	}

	switch msg.String() {
	case "left", "h", "esc", "backspace", "q":
		m.mode = viewLibraryItems
		m.statusMsg = ""
		return m, nil
	case "up", "k":
		if m.genreCursor > 0 {
			m.genreCursor--
			adjust()
		}
	case "down", "j":
		if m.genreCursor < total-1 {
			m.genreCursor++
			adjust()
		}
	case "r":
		m.client.ClearCache("genres")
		m.loading = true
		return m, m.loadGenresCmd(m.activeLibrary.ID)
	case "right", "l", "enter":
		if m.genreCursor == 0 {
			m.libGenre = ""
		} else if m.genreCursor-1 < len(m.libGenres) {
			m.libGenre = m.libGenres[m.genreCursor-1]
		}
		m.libPage = 0
		m.saveCurrentLibraryFilter()
		m.mode = viewLibraryItems
		m.loading = true
		label := m.libGenre
		if label == "" {
			label = i18n.T("genre_all")
		}
		m.statusMsg = i18n.Tf("st_genre_filtering", label)
		return m, m.loadLibraryItemsCmd(m.activeLibrary)
	}
	return m, nil
}

func (m Model) isPlayableItem(chosen emby.Item) bool {
	if m.mode == viewHome && m.tab == tabLibraries {
		return false
	}
	switch chosen.Type {
	case "Series", "Season", "BoxSet", "CollectionFolder", "Folder":
		return false
	default:
		return true
	}
}

func (m *Model) returnFromSeries() {
	target := m.seriesReturnMode
	if target == viewLogin {
		target = viewHome
	}
	m.mode = target
	if target == viewHome {
		m.focus = focusList
	}
	m.cursor = m.seriesReturnCursor
	m.scrollOffset = m.seriesReturnScroll
	if m.seriesReturnTitle != "" {
		m.subTitle = m.seriesReturnTitle
	}
}

func (m Model) activateItem(chosen emby.Item) (tea.Model, tea.Cmd) {
	switch {
	case m.mode == viewHome && m.tab == tabLibraries, chosen.Type == "BoxSet":
		if m.mode == viewHome {
			m.homeCursor = m.cursor
			m.homeScroll = m.scrollOffset
		}
		m.activeLibrary = chosen
		m.libPage = 0
		m.libTotalCount = 0
		m.libFocusSort = false
		m.editingYear = false
		m.loadSavedLibraryFilter(chosen.ID)
		m.loading = true
		m.statusMsg = i18n.Tf("st_loading_item", chosen.Name)
		return m, m.loadLibraryItemsCmd(chosen)

	case chosen.Type == "Series":
		m.seriesReturnMode = m.mode
		m.seriesReturnCursor = m.cursor
		m.seriesReturnScroll = m.scrollOffset
		m.seriesReturnTitle = m.subTitle
		if m.mode == viewHome {
			m.homeCursor = m.cursor
			m.homeScroll = m.scrollOffset
		}
		m.activeSeries = chosen
		m.loading = true
		m.statusMsg = i18n.T("st_loading_seasons")
		return m, m.loadSeasonsCmd(chosen)

	case m.mode == viewSeasons || chosen.Type == "Season":
		m.seasonCursor = m.cursor
		m.seasonScroll = m.scrollOffset
		m.activeSeason = chosen
		m.loading = true
		m.statusMsg = i18n.T("st_loading_episodes")
		return m, m.loadEpisodesCmd(m.activeSeries, chosen)

	default:
		// Play Movie / Episode / Video directly with defaults
		playCtx, cancel := context.WithCancel(context.Background())
		ch := make(chan string, 16)
		m.returnMode = m.mode
		m.playCancel = cancel
		m.playStatusCh = ch
		m.playingItem = chosen
		m.mode = viewPlaying
		m.errMsg = ""
		m.statusMsg = i18n.T("st_play_starting")
		return m, tea.Batch(m.startPlayCmd(playCtx, chosen, ch), waitPlayStatus(ch))
	}
}

func (m Model) viewTopServerBar() string {
	var parts []string
	parts = append(parts, titleStyle.Render("▶ kage")+dimStyle.Render(m.version))

	for i, s := range m.cfg.Servers {
		label := s.DisplayName()
		isActive := m.srv != nil && m.srv.DisplayName() == label
		if m.focus == focusServers && m.serverCursor == i {
			parts = append(parts, tabFocusedStyle.Render("▸ "+label))
		} else if isActive {
			parts = append(parts, tabActiveStyle.Render(label))
		} else {
			parts = append(parts, tabInactiveStyle.Render(label))
		}
	}

	addIdx := len(m.cfg.Servers)
	if m.focus == focusServers && m.serverCursor == addIdx {
		parts = append(parts, tabFocusedStyle.Render("▸ "+i18n.T("add_short")))
	} else {
		parts = append(parts, dimStyle.Render(" "+i18n.T("add_short")+" "))
	}

	return strings.Join(parts, " ")
}

func (m Model) viewGenrePickerScreen() string {
	var b strings.Builder
	b.WriteString(selectedStyle.Render(i18n.T("genre_picker_title")) + normalStyle.Render(m.subTitle) + "\n\n")

	allOpts := make([]string, 0, len(m.libGenres)+1)
	allOpts = append(allOpts, i18n.T("genre_all_full"))
	allOpts = append(allOpts, m.libGenres...)

	vh := m.height - 10
	if vh < 8 {
		vh = 8
	}
	end := m.genreScroll + vh
	if end > len(allOpts) {
		end = len(allOpts)
	}
	for i := m.genreScroll; i < end; i++ {
		opt := allOpts[i]
		activeTag := ""
		if (i == 0 && m.libGenre == "") || (i > 0 && opt == m.libGenre) {
			activeTag = selectedStyle.Render(i18n.T("current_tag"))
		}
		if i == m.genreCursor {
			b.WriteString(selectedStyle.Render("▸ "+opt) + activeTag + "\n")
		} else {
			b.WriteString("  " + normalStyle.Render(opt) + activeTag + "\n")
		}
	}

	b.WriteString("\n" + dimStyle.Render(i18n.T("genre_picker_help")))
	return boxStyle.Render(b.String())
}

func (m Model) viewBrowseScreen() string {
	var b strings.Builder

	if m.mode == viewHome {
		tabs := []struct {
			t    homeTab
			name string
		}{
			{tabResume, i18n.T("tab_resume")},
			{tabLibraries, i18n.T("tab_libraries")},
			{tabSearch, i18n.T("tab_search")},
			{tabFavorites, i18n.T("tab_favorites")},
		}
		var tabStrs []string
		for _, tb := range tabs {
			if m.tab == tb.t {
				if m.focus == focusTabs {
					tabStrs = append(tabStrs, tabFocusedStyle.Render("▸ "+tb.name))
				} else {
					tabStrs = append(tabStrs, tabActiveStyle.Render(tb.name))
				}
			} else {
				tabStrs = append(tabStrs, tabInactiveStyle.Render(tb.name))
			}
		}
		b.WriteString(strings.Join(tabStrs, " ") + "\n")
		if m.tab == tabSearch {
			b.WriteString("\n" + m.searchInput.View() + "\n")
		}
		b.WriteString("\n")
	} else if m.mode == viewLibraryItems {
		orderArrow := "↓"
		if !m.libSortDesc {
			orderArrow = "↑"
		}
		var sortParts []string
		for i, opt := range libSortOptions {
			label := i18n.T(opt.labelKey)
			if i == m.libSortIdx {
				label = label + " " + orderArrow
				if m.libFocusSort {
					sortParts = append(sortParts, tabFocusedStyle.Render("▸ "+label))
				} else {
					sortParts = append(sortParts, tabActiveStyle.Render(label))
				}
			} else {
				sortParts = append(sortParts, tabInactiveStyle.Render(label))
			}
		}
		pageInfo := dimStyle.Render(i18n.Tf("page_info", m.libPage+1, m.libTotalPages(), m.libTotalCount))
		yearBadge := tabInactiveStyle.Render(i18n.T("year_label") + ": " + m.yearRangeLabel())
		if m.libMinYear > 0 || m.libMaxYear > 0 {
			yearBadge = tabActiveStyle.Render(i18n.T("year_label") + ": " + m.yearRangeLabel())
		}
		genreLabel := m.libGenre
		if genreLabel == "" {
			genreLabel = i18n.T("genre_all")
		}
		genreBadge := tabInactiveStyle.Render(i18n.T("genre_label") + ": " + genreLabel)
		if m.libGenre != "" {
			genreBadge = tabActiveStyle.Render(i18n.T("genre_label") + ": " + genreLabel)
		}
		b.WriteString(selectedStyle.Render("▸ "+m.subTitle) + pageInfo + "  " + yearBadge + " " + genreBadge + "\n")
		b.WriteString(strings.Join(sortParts, " ") + "\n")
		if m.editingYear {
			b.WriteString("\n" + selectedStyle.Render(i18n.T("custom_year_prompt")) + m.yearInput.View() + "\n")
		}
		b.WriteString("\n")
	} else {
		b.WriteString(selectedStyle.Render("▸ "+m.subTitle) + "  " + dimStyle.Render(i18n.T("back_hint")) + "\n\n")
	}

	items := m.currentItems()
	if m.loading && len(items) == 0 {
		b.WriteString(dimStyle.Render("  " + i18n.T("loading") + "\n"))
	} else if len(items) == 0 {
		b.WriteString(dimStyle.Render("  " + i18n.T("empty") + "\n"))
	} else {
		vh := m.listViewportHeight()
		end := m.scrollOffset + vh
		if end > len(items) {
			end = len(items)
		}
		rowWidth := m.width - 4
		if rowWidth < 56 {
			rowWidth = 56
		}
		if rowWidth > 100 {
			rowWidth = 100
		}
		rendered := 0
		for i := m.scrollOffset; i < end; i++ {
			it := items[i]
			isSelected := i == m.cursor && ((m.mode != viewHome || m.focus == focusList) && (m.mode != viewLibraryItems || !m.libFocusSort))
			b.WriteString(m.renderItemRow(it, isSelected, rowWidth) + "\n")
			rendered++
		}
		for rendered < vh {
			b.WriteString("\n")
			rendered++
		}

		// Fixed-height preview panel pinned at the bottom so viewport never jumps
		var previewItem *emby.Item
		if m.cursor >= 0 && m.cursor < len(items) && ((m.mode != viewHome || m.focus == focusList) && (m.mode != viewLibraryItems || !m.libFocusSort)) {
			previewItem = &items[m.cursor]
		}
		b.WriteString("\n" + m.viewItemDetailFixed(previewItem))
	}

	if m.mode == viewLibraryItems {
		b.WriteString("\n" + dimStyle.Render(i18n.T("lib_help")))
	} else {
		b.WriteString("\n" + dimStyle.Render(i18n.T("home_help")))
	}
	return b.String()
}

func truncateWidth(s string, maxW int) string {
	if maxW <= 0 || lipgloss.Width(s) <= maxW {
		return s
	}
	var sb strings.Builder
	curW := 0
	for _, r := range s {
		rw := lipgloss.Width(string(r))
		if curW+rw > maxW-1 {
			sb.WriteString("…")
			break
		}
		sb.WriteRune(r)
		curW += rw
	}
	return sb.String()
}

func (m Model) renderItemRow(it emby.Item, selected bool, rowWidth int) string {
	// Build right-aligned metadata columns: [Year] [Rating] [Duration/Progress]
	var rightParts []string
	if y := it.Year(); y > 0 {
		rightParts = append(rightParts, dimStyle.Render(fmt.Sprintf("%4d", y)))
	}
	if r := it.RatingString(); r != "" {
		rightParts = append(rightParts, ratingStyle.Render(fmt.Sprintf("%5s", r)))
	}
	if prog := it.ProgressString(); prog != "" {
		rightParts = append(rightParts, dimStyle.Render(fmt.Sprintf("%9s", prog)))
	}
	rightStr := strings.Join(rightParts, "  ")
	rightW := lipgloss.Width(rightStr)

	favPlainW := 0
	favStyled := ""
	if it.UserData.IsFavorite {
		favPlainW = 2
		favStyled = " " + errStyle.Render("♥")
	}

	prefixW := 2 // "▸ " or "  "
	minGap := 2
	maxTitleW := rowWidth - prefixW - favPlainW - rightW - minGap
	if rightW == 0 {
		maxTitleW = rowWidth - prefixW - favPlainW
	}
	if maxTitleW < 16 {
		maxTitleW = 16
	}

	title := truncateWidth(it.BaseTitle(), maxTitleW)
	var leftStr string
	if selected {
		leftStr = selectedStyle.Render("▸ "+title) + favStyled
	} else {
		leftStr = "  " + normalStyle.Render(title) + favStyled
	}

	if rightW == 0 {
		return leftStr
	}

	leftW := lipgloss.Width(leftStr)
	gap := rowWidth - leftW - rightW
	if gap < 2 {
		gap = 2
	}
	return leftStr + strings.Repeat(" ", gap) + rightStr
}

func (m Model) viewItemDetailPlain(it emby.Item) string {
	var meta []string
	if it.OriginalTitle != "" && it.OriginalTitle != it.Name {
		meta = append(meta, i18n.T("meta_orig")+it.OriginalTitle)
	}
	if y := it.Year(); y > 0 {
		meta = append(meta, i18n.Tf("meta_year", y))
	}
	if r := it.RatingString(); r != "" {
		meta = append(meta, r)
	}
	if len(it.Genres) > 0 {
		meta = append(meta, strings.Join(it.Genres, "/"))
	}

	overview := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(it.Overview, "\r\n", " "), "\n", " "))
	runes := []rune(overview)
	if len(runes) > 140 {
		overview = string(runes[:140]) + "..."
	}

	var lines []string
	if len(meta) > 0 {
		lines = append(lines, normalStyle.Render(strings.Join(meta, "  ·  ")))
	}
	if overview != "" {
		lines = append(lines, dimStyle.Render(overview))
	}
	return strings.Join(lines, "\n")
}

func splitFixedLines(text string, maxW, maxLines int) []string {
	lines := make([]string, maxLines)
	rest := strings.TrimSpace(text)
	for idx := 0; idx < maxLines && rest != ""; idx++ {
		if idx == maxLines-1 {
			lines[idx] = truncateWidth(rest, maxW)
			break
		}
		var sb strings.Builder
		curW := 0
		splitPos := len(rest)
		for i, r := range rest {
			rw := lipgloss.Width(string(r))
			if curW+rw > maxW {
				splitPos = i
				break
			}
			sb.WriteRune(r)
			curW += rw
		}
		lines[idx] = sb.String()
		if splitPos < len(rest) {
			rest = strings.TrimSpace(rest[splitPos:])
		} else {
			rest = ""
		}
	}
	return lines
}

func (m Model) viewItemDetailFixed(it *emby.Item) string {
	w := m.width - 4
	if w < 56 {
		w = 56
	}
	if w > 100 {
		w = 100
	}
	innerW := w - 4 // border (2) + horizontal padding (2)
	if innerW < 20 {
		innerW = 20
	}

	if it == nil {
		return boxStyle.Width(w).Height(4).MaxHeight(6).Render(dimStyle.Render(" \n \n \n ")) + "\n"
	}

	var meta []string
	if it.OriginalTitle != "" && it.OriginalTitle != it.Name {
		meta = append(meta, i18n.T("meta_orig")+it.OriginalTitle)
	}
	if y := it.Year(); y > 0 {
		meta = append(meta, i18n.Tf("meta_year", y))
	}
	if r := it.RatingString(); r != "" {
		meta = append(meta, r)
	}
	if len(it.Genres) > 0 {
		meta = append(meta, strings.Join(it.Genres, "/"))
	}
	if it.UserData.PlayCount > 0 {
		meta = append(meta, i18n.Tf("meta_played_count", it.UserData.PlayCount))
	} else if it.UserData.Played {
		meta = append(meta, i18n.T("meta_played"))
	}
	if it.Type == "Series" && it.UserData.UnplayedItemCount > 0 {
		meta = append(meta, i18n.Tf("meta_unplayed", it.UserData.UnplayedItemCount))
	}
	line1 := truncateWidth(strings.Join(meta, "  ·  "), innerW)
	if line1 == "" {
		line1 = truncateWidth(it.BaseTitle(), innerW)
	}

	overview := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(it.Overview, "\r\n", " "), "\n", " "))
	ovLines := splitFixedLines(overview, innerW, 3)
	if overview == "" {
		ovLines[0] = i18n.T("no_overview")
	}

	content := normalStyle.Render(line1) + "\n" +
		dimStyle.Render(ovLines[0]) + "\n" +
		dimStyle.Render(ovLines[1]) + "\n" +
		dimStyle.Render(ovLines[2])
	return boxStyle.Width(w).Height(4).MaxHeight(6).Render(content) + "\n"
}
