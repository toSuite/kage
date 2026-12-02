package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/toSuite/kage/internal/config"
	"github.com/toSuite/kage/internal/emby"
	"github.com/toSuite/kage/internal/i18n"
	"github.com/toSuite/kage/internal/player"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// RepoURL is the project's public GitHub repository URL.
const RepoURL = "https://github.com/toSuite/kage"

type viewMode int

const (
	viewLogin viewMode = iota
	viewServers
	viewHome
	viewLibraryItems
	viewGenrePicker
	viewSeasons
	viewEpisodes
	viewSimilar
	viewPlayConfig
	viewPlaying
	viewNextUp
)

type homeTab int

const (
	tabResume homeTab = iota
	tabLibraries
	tabSearch
	tabFavorites
)

type homeFocus int

const (
	focusList homeFocus = iota
	focusTabs
	focusServers
)

// Messages
type itemsLoadedMsg struct {
	target     viewMode
	tab        homeTab
	items      []emby.Item
	totalCount int
	title      string
	err        error
}

type loginDoneMsg struct {
	srv config.ServerConfig
	err error
}

type playFinishedMsg struct {
	item   emby.Item
	result *player.PlayResult
	err    error
}

type playbackInfoLoadedMsg struct {
	item emby.Item
	info *emby.PlaybackInfoResponse
	err  error
}

type favoriteToggledMsg struct {
	itemID     string
	title      string
	isFavorite bool
	err        error
}

type coverLoadedMsg struct {
	itemID  string
	art     string
	pxW     int
	pxH     int
	isSixel bool
	err     error
}

type debouncedLibLoadMsg struct {
	seq int
}

type genresLoadedMsg struct {
	libraryID string
	genres    []string
	err       error
}

type statusTickMsg string

type nextEpisodeLoadedMsg struct {
	prev emby.Item
	next *emby.Item
	err  error
}

type nextUpTickMsg struct {
	seq int
}

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7DCFFF")).
			Padding(0, 1)

	tabActiveStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1A1B26")).
			Background(lipgloss.Color("#7AA2F7")).
			Padding(0, 1)

	tabFocusedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#1A1B26")).
			Background(lipgloss.Color("#9ECE6A")).
			Padding(0, 1)

	tabInactiveStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("#A9B1D6")).
				Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#9ECE6A"))

	normalStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#C0CAF5"))

	dimStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#565F89"))

	errStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F7768E"))

	ratingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#E0AF68"))

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("#3B4261")).
			Padding(0, 1)
)

type Model struct {
	cfg     *config.Config
	srv     *config.ServerConfig
	client  *emby.Client
	version string

	mode   viewMode
	tab    homeTab
	focus  homeFocus
	width  int
	height int

	// Lists & navigation
	resumeItems   []emby.Item
	libraries     []emby.Item
	searchItems   []emby.Item
	favoriteItems []emby.Item
	subItems      []emby.Item
	similarItems  []emby.Item
	similarTitle  string
	similarTarget emby.Item
	seasons       []emby.Item
	episodes      []emby.Item
	cursor        int
	scrollOffset  int

	subTitle      string
	activeLibrary emby.Item
	activeSeries  emby.Item
	activeSeason  emby.Item

	// Library sort, year filter & pagination state
	libSortIdx    int
	libSortDesc   bool
	libPage       int
	libPageSize   int
	libTotalCount int
	libFocusSort  bool
	libYearIdx    int
	libMinYear    int
	libMaxYear    int
	libGenre      string
	libGenres     []string
	genreCursor   int
	genreScroll   int
	libReqSeq     int // debounce sequence for sort/year changes
	yearInput     textinput.Model
	editingYear   bool

	// Saved parent cursors so pressing ← restores exact scroll position
	homeCursor         int
	homeScroll         int
	seasonCursor       int
	seasonScroll       int
	serverCursor       int
	seriesReturnMode   viewMode
	seriesReturnCursor int
	seriesReturnScroll int
	seriesReturnTitle  string

	// Inputs
	searchInput      textinput.Model
	loginInputs      []textinput.Model
	loginFocus       int
	editingServerIdx int
	loginReturnMode  viewMode
	uaInput          textinput.Model
	editingGlobalUA  bool

	// Status
	loading         bool
	statusMsg       string
	errMsg          string
	playingItem     emby.Item
	playStatusCh    chan string
	playCancel      context.CancelFunc
	nextUpItem      *emby.Item
	nextUpCountdown int
	nextUpSeq       int

	// Play configuration (source -> audio -> subtitle)
	returnMode        viewMode
	configItem        emby.Item
	configPlayback    *emby.PlaybackInfoResponse
	configCover       string
	configCoverW      int // rendered pixel width
	configCoverH      int // rendered pixel height
	configCoverSixel  bool
	configCoverItemID string
	configRow         int
	selectedSourceIdx int
	selectedAudioIdx  int // 0 = default, 1..N = AudioStreams[idx-1]
	selectedSubIdx    int // 0 = default, 1 = off, 2..N = SubtitleStreams[idx-2]
}

func NewModel(cfg *config.Config, forceLogin bool, version string) Model {
	if strings.TrimSpace(version) == "" {
		version = "dev"
	}
	si := textinput.New()
	si.Placeholder = "Search movies or series... (Enter)"
	si.CharLimit = 100
	si.Width = 48

	yi := textinput.New()
	yi.Placeholder = "e.g. 1995-2005, 2020-, -1999, 2024 (empty=all)"
	yi.CharLimit = 20
	yi.Width = 46

	ui := textinput.New()
	ui.Placeholder = "e.g. Emby-CLI/0.1.0 (empty = default)"
	ui.CharLimit = 120
	ui.Width = 54

	inputs := make([]textinput.Model, 5)
	placeholders := []string{
		"https://emby.example.com:443",
		"username",
		"password",
		"optional server alias",
		"optional User-Agent (blank = global default)",
	}
	for i := range inputs {
		ti := textinput.New()
		ti.Placeholder = placeholders[i]
		ti.CharLimit = 200
		ti.Width = 54
		if i == 2 {
			ti.EchoMode = textinput.EchoPassword
			ti.EchoCharacter = '•'
		}
		inputs[i] = ti
	}
	inputs[0].Focus()

	m := Model{
		cfg:              cfg,
		version:          version,
		width:            96,
		height:           28,
		searchInput:      si,
		yearInput:        yi,
		uaInput:          ui,
		loginInputs:      inputs,
		editingServerIdx: -1,
		tab:              tabResume,
		libSortDesc:      true,
		libPageSize:      50,
	}

	srv := cfg.CurrentServer()
	if srv == nil || srv.Token == "" || forceLogin {
		m.mode = viewLogin
		if srv != nil {
			m.loginInputs[0].SetValue(srv.URL)
			m.loginInputs[1].SetValue(srv.Username)
			alias := srv.Name
			if alias == srv.URL {
				alias = ""
			}
			m.loginInputs[3].SetValue(alias)
			m.loginInputs[4].SetValue(srv.UserAgent)
		} else {
			m.loginInputs[4].SetValue(cfg.UserAgent)
		}
	} else {
		m.srv = srv
		m.client = emby.NewClient(cfg, srv)
		m.mode = viewHome
		m.loading = true
		m.statusMsg = i18n.T("st_loading_resume")
	}

	return m
}

func (m Model) Init() tea.Cmd {
	if m.mode == viewLogin {
		return textinput.Blink
	}
	return tea.Batch(m.loadResumeCmd(), m.loadLibrariesCmd())
}

func (m Model) currentItems() []emby.Item {
	switch m.mode {
	case viewHome:
		switch m.tab {
		case tabResume:
			return m.resumeItems
		case tabLibraries:
			return m.libraries
		case tabSearch:
			return m.searchItems
		case tabFavorites:
			return m.favoriteItems
		}
	case viewLibraryItems:
		return m.subItems
	case viewSeasons:
		return m.seasons
	case viewEpisodes:
		return m.episodes
	case viewSimilar:
		return m.similarItems
	}
	return nil
}

func (m *Model) resetCursor() {
	m.cursor = 0
	m.scrollOffset = 0
}

func (m Model) listViewportHeight() int {
	h := m.height - 16
	if h < 6 {
		h = 6
	}
	return h
}

func (m *Model) adjustScroll() {
	vh := m.listViewportHeight()
	if m.cursor < m.scrollOffset {
		m.scrollOffset = m.cursor
	}
	if m.cursor >= m.scrollOffset+vh {
		m.scrollOffset = m.cursor - vh + 1
	}
	if m.scrollOffset < 0 {
		m.scrollOffset = 0
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case loginDoneMsg:
		m.loading = false
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.errMsg = ""
		wasEdit := m.editingServerIdx >= 0
		m.editingServerIdx = -1
		srv := msg.srv
		// If we edited a non-active server from viewServers, return to viewServers cleanly
		if wasEdit && m.loginReturnMode == viewServers && m.srv != nil && m.srv.URL != srv.URL && m.srv.DisplayName() != srv.DisplayName() {
			m.mode = viewServers
			m.statusMsg = i18n.Tf("st_srv_saved", srv.DisplayName())
			return m, nil
		}
		m.srv = &srv
		m.client = emby.NewClient(m.cfg, m.srv)
		m.mode = viewHome
		m.focus = focusList
		m.syncServerBarCursor()
		if wasEdit {
			m.statusMsg = i18n.Tf("st_srv_updated", srv.DisplayName())
			return m, tea.Batch(m.loadResumeCmd(), m.loadLibrariesCmd())
		}
		m.tab = tabResume
		m.resetCursor()
		m.loading = true
		m.statusMsg = i18n.T("st_auth_ok")
		return m, tea.Batch(m.loadResumeCmd(), m.loadLibrariesCmd())

	case itemsLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.errMsg = msg.err.Error()
			return m, nil
		}
		m.errMsg = ""
		switch msg.target {
		case viewHome:
			switch msg.tab {
			case tabResume:
				m.resumeItems = msg.items
				m.statusMsg = i18n.Tf("st_resume_count", len(msg.items))
			case tabLibraries:
				m.libraries = msg.items
			case tabSearch:
				m.searchItems = msg.items
				m.statusMsg = i18n.Tf("st_search_count", len(msg.items))
				m.resetCursor()
			case tabFavorites:
				m.favoriteItems = msg.items
				m.statusMsg = i18n.Tf("st_fav_count", len(msg.items))
			}
		case viewLibraryItems:
			m.subItems = msg.items
			m.libTotalCount = msg.totalCount
			m.subTitle = msg.title
			m.mode = viewLibraryItems
			m.resetCursor()
			m.statusMsg = i18n.Tf("st_lib_page", msg.title, m.libPage+1, m.libTotalPages(), msg.totalCount)
		case viewSeasons:
			m.seasons = msg.items
			m.subTitle = msg.title
			m.mode = viewSeasons
			m.resetCursor()
			if len(msg.items) == 1 {
				m.activeSeason = msg.items[0]
				m.loading = true
				return m, m.loadEpisodesCmd(m.activeSeries, msg.items[0])
			}
		case viewEpisodes:
			m.episodes = msg.items
			m.subTitle = msg.title
			m.mode = viewEpisodes
			m.resetCursor()
			m.statusMsg = i18n.Tf("st_episodes_count", len(msg.items))
		case viewSimilar:
			m.similarItems = msg.items
			m.similarTitle = msg.title
			m.subTitle = msg.title
			m.mode = viewSimilar
			m.resetCursor()
			m.statusMsg = i18n.Tf("st_similar_count", msg.title, len(msg.items))
		}
		return m, nil

	case favoriteToggledMsg:
		if msg.err != nil {
			m.errMsg = i18n.Tf("st_fav_err", msg.err)
			return m, nil
		}
		m.errMsg = ""
		m.updateItemFavoriteLocal(msg.itemID, msg.isFavorite)
		if msg.isFavorite {
			m.statusMsg = i18n.Tf("st_fav_added", msg.title)
		} else {
			m.statusMsg = i18n.Tf("st_fav_removed", msg.title)
		}
		return m, m.loadFavoritesCmd()

	case genresLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.errMsg = i18n.Tf("st_genres_err", msg.err)
			return m, nil
		}
		if len(msg.genres) == 0 {
			m.statusMsg = i18n.T("st_genres_empty")
			return m, nil
		}
		m.errMsg = ""
		m.libGenres = msg.genres
		m.genreCursor = 0
		m.genreScroll = 0
		if m.libGenre != "" {
			for i, g := range m.libGenres {
				if g == m.libGenre {
					m.genreCursor = i + 1
					break
				}
			}
		}
		m.mode = viewGenrePicker
		m.statusMsg = i18n.Tf("st_genres_count", len(m.libGenres))
		return m, nil

	case debouncedLibLoadMsg:
		if msg.seq != m.libReqSeq || m.mode != viewLibraryItems {
			return m, nil
		}
		m.loading = true
		return m, m.loadLibraryItemsCmd(m.activeLibrary)

	case coverLoadedMsg:
		if msg.err == nil && msg.art != "" && msg.itemID == m.configCoverItemID {
			m.configCover = msg.art
			m.configCoverW = msg.pxW
			m.configCoverH = msg.pxH
			m.configCoverSixel = msg.isSixel
		}
		return m, nil

	case playbackInfoLoadedMsg:
		m.loading = false
		if msg.err != nil {
			m.errMsg = i18n.Tf("st_cfg_err", msg.err)
			return m, nil
		}
		if msg.info == nil || len(msg.info.MediaSources) == 0 {
			m.errMsg = i18n.T("st_cfg_no_sources")
			return m, nil
		}
		m.errMsg = ""
		m.configItem = msg.item
		m.configPlayback = msg.info
		m.configRow = 0
		m.selectedSourceIdx = 0
		m.syncPlayConfigTracks()
		m.mode = viewPlayConfig
		m.statusMsg = i18n.Tf("st_cfg_sources", len(msg.info.MediaSources))
		return m, nil

	case statusTickMsg:
		m.statusMsg = string(msg)
		if m.mode == viewPlaying && m.playStatusCh != nil {
			return m, waitPlayStatus(m.playStatusCh)
		}
		return m, nil

	case playFinishedMsg:
		// Refresh resume list in background (bypass cache so progress is fresh)
		if m.client != nil {
			m.client.ClearCache("resume")
		}
		if msg.err == nil && msg.result != nil && msg.result.Completed &&
			msg.item.Type == "Episode" && msg.item.SeriesID != "" &&
			m.cfg.AutoPlayNextEnabled() && m.client != nil {
			m.errMsg = ""
			m.statusMsg = i18n.T("st_checking_next")
			return m, tea.Batch(m.loadResumeCmd(), m.loadNextEpisodeCmd(msg.item))
		}
		m.finishPlayReturn(msg.item)
		if msg.err != nil {
			m.errMsg = msg.err.Error()
		} else {
			m.errMsg = ""
			m.statusMsg = i18n.T("st_play_done")
			if msg.result != nil && msg.result.Completed {
				m.statusMsg = i18n.T("st_play_completed")
			}
		}
		return m, m.loadResumeCmd()

	case nextEpisodeLoadedMsg:
		if msg.err == nil && msg.next != nil {
			m.nextUpItem = msg.next
			m.nextUpCountdown = 5
			m.nextUpSeq++
			m.mode = viewNextUp
			m.errMsg = ""
			m.statusMsg = ""
			return m, nextUpTickCmd(m.nextUpSeq)
		}
		m.finishPlayReturn(msg.prev)
		m.errMsg = ""
		m.statusMsg = i18n.T("st_play_completed")
		return m, nil

	case nextUpTickMsg:
		if m.mode != viewNextUp || msg.seq != m.nextUpSeq || m.nextUpItem == nil {
			return m, nil
		}
		m.nextUpCountdown--
		if m.nextUpCountdown <= 0 {
			return m.startNextEpisode(*m.nextUpItem)
		}
		return m, nextUpTickCmd(m.nextUpSeq)

	case tea.KeyMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.mode == viewNextUp {
			return m.updateNextUp(msg)
		}
		if m.mode == viewPlaying {
			if msg.String() == "esc" || msg.String() == "q" {
				if m.playCancel != nil {
					m.playCancel()
					m.playCancel = nil
					m.statusMsg = i18n.T("st_play_stopping")
				}
			}
			return m, nil
		}
		if m.mode == viewLogin {
			return m.updateLogin(msg)
		}
		if m.mode == viewServers {
			return m.updateServers(msg)
		}
		if m.mode == viewGenrePicker {
			return m.updateGenrePicker(msg)
		}
		if m.mode == viewPlayConfig {
			return m.updatePlayConfig(msg)
		}
		if m.mode == viewLibraryItems && m.editingYear {
			return m.updateYearInput(msg)
		}
		if m.mode == viewHome && m.tab == tabSearch && m.searchInput.Focused() {
			return m.updateSearchInput(msg)
		}
		return m.updateNavigation(msg)
	}

	return m, nil
}

func (m Model) View() string {
	var b strings.Builder

	if m.mode == viewHome && len(m.cfg.Servers) > 0 {
		b.WriteString(m.viewTopServerBar() + "\n\n")
	} else {
		serverLabel := i18n.T("not_logged_in")
		if m.srv != nil {
			serverLabel = fmt.Sprintf("[%s (%s)]", m.srv.DisplayName(), m.srv.Username)
		}
		header := titleStyle.Render("▶ kage") + dimStyle.Render(m.version) + "  " + dimStyle.Render(serverLabel)
		b.WriteString(header + "\n\n")
	}

	switch m.mode {
	case viewLogin:
		b.WriteString(m.viewLoginScreen())
	case viewServers:
		b.WriteString(m.viewServersScreen())
	case viewGenrePicker:
		b.WriteString(m.viewGenrePickerScreen())
	case viewPlayConfig:
		b.WriteString(m.viewPlayConfigScreen())
	case viewPlaying:
		b.WriteString(m.viewPlayingScreen())
	case viewNextUp:
		b.WriteString(m.viewNextUpScreen())
	default:
		b.WriteString(m.viewBrowseScreen())
	}

	if m.errMsg != "" {
		b.WriteString("\n" + errStyle.Render(i18n.T("error_prefix")+m.errMsg))
	} else if m.statusMsg != "" {
		b.WriteString("\n" + dimStyle.Render("• "+m.statusMsg))
	}

	// Overlay Sixel pixel graphics cleanly inside the left cover placeholder box
	if m.mode == viewPlayConfig && m.configCover != "" && m.configCoverSixel {
		b.WriteString("\x1b[s\x1b[4;3H" + m.configCover + "\x1b[u")
	}

	return b.String()
}

func (m *Model) finishPlayReturn(item emby.Item) {
	if m.returnMode != 0 && m.returnMode != viewPlayConfig && m.returnMode != viewPlaying && m.returnMode != viewNextUp {
		m.mode = m.returnMode
	} else {
		m.mode = viewHome
		if len(m.episodes) > 0 && item.Type == "Episode" {
			m.mode = viewEpisodes
		}
	}
}

func (m Model) startNextEpisode(next emby.Item) (tea.Model, tea.Cmd) {
	playCtx, cancel := context.WithCancel(context.Background())
	ch := make(chan string, 16)
	m.nextUpItem = nil
	m.nextUpSeq++
	m.playCancel = cancel
	m.playStatusCh = ch
	m.playingItem = next
	m.mode = viewPlaying
	m.errMsg = ""
	m.statusMsg = i18n.T("st_play_starting")
	return m, tea.Batch(m.startPlayCmd(playCtx, next, ch), waitPlayStatus(ch))
}

func (m Model) updateNextUp(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "enter", "right", "l":
		if m.nextUpItem != nil {
			return m.startNextEpisode(*m.nextUpItem)
		}
		return m, nil
	case "left", "h", "esc", "backspace", "q":
		prev := m.playingItem
		m.nextUpSeq++
		m.nextUpItem = nil
		m.finishPlayReturn(prev)
		m.errMsg = ""
		m.statusMsg = i18n.T("st_next_cancelled")
		return m, nil
	}
	return m, nil
}
