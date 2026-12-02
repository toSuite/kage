package tui

import (
	"fmt"
	"strings"

	"github.com/toSuite/kage/internal/config"
	"github.com/toSuite/kage/internal/emby"
	"github.com/toSuite/kage/internal/i18n"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) updateLogin(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.editingServerIdx = -1
		if m.loginReturnMode == viewServers && len(m.cfg.Servers) > 0 {
			m.mode = viewServers
			m.errMsg = ""
			return m, nil
		}
		if m.srv != nil {
			m.mode = viewHome
			m.errMsg = ""
			return m, nil
		}
		return m, tea.Quit
	case "tab", "down":
		m.loginInputs[m.loginFocus].Blur()
		m.loginFocus = (m.loginFocus + 1) % len(m.loginInputs)
		m.loginInputs[m.loginFocus].Focus()
		return m, nil
	case "shift+tab", "up":
		m.loginInputs[m.loginFocus].Blur()
		m.loginFocus = (m.loginFocus - 1 + len(m.loginInputs)) % len(m.loginInputs)
		m.loginInputs[m.loginFocus].Focus()
		return m, nil
	case "enter":
		if m.loginFocus < len(m.loginInputs)-1 {
			m.loginInputs[m.loginFocus].Blur()
			m.loginFocus++
			m.loginInputs[m.loginFocus].Focus()
			return m, nil
		}
		m.loading = true
		m.errMsg = ""
		m.statusMsg = i18n.T("st_auth_connecting")
		return m, m.loginCmd()
	}

	var cmd tea.Cmd
	m.loginInputs[m.loginFocus], cmd = m.loginInputs[m.loginFocus].Update(msg)
	return m, cmd
}

func (m *Model) syncServerBarCursor() {
	m.serverCursor = 0
	if m.srv != nil {
		for i, s := range m.cfg.Servers {
			if s.DisplayName() == m.srv.DisplayName() {
				m.serverCursor = i
				break
			}
		}
	}
}

func (m Model) moveServerBar(delta int) (tea.Model, tea.Cmd) {
	total := len(m.cfg.Servers) + 1 // last item is "+ 添加"
	m.serverCursor = (m.serverCursor + delta + total) % total
	if m.serverCursor < len(m.cfg.Servers) {
		chosen := m.cfg.Servers[m.serverCursor]
		if m.srv == nil || m.srv.DisplayName() != chosen.DisplayName() {
			return m.switchToServerKeepFocus(chosen, focusServers)
		}
		m.statusMsg = i18n.Tf("st_srv_bar_hint", chosen.DisplayName())
	} else {
		m.statusMsg = i18n.T("st_srv_add_hint")
	}
	return m, nil
}

func (m Model) switchToServerKeepFocus(srv config.ServerConfig, keepFocus homeFocus) (tea.Model, tea.Cmd) {
	nextM, cmd := m.switchToServer(srv)
	nm := nextM.(Model)
	nm.focus = keepFocus
	nm.syncServerBarCursor()
	return nm, cmd
}

func (m *Model) openServerList() {
	m.mode = viewServers
	m.errMsg = ""
	m.statusMsg = i18n.Tf("st_srv_list_hint", len(m.cfg.Servers))
	m.syncServerBarCursor()
}

func (m *Model) openAddServerLogin() tea.Cmd {
	m.loginReturnMode = m.mode
	m.editingServerIdx = -1
	m.mode = viewLogin
	m.errMsg = ""
	m.statusMsg = i18n.T("st_srv_add_form")
	m.loginFocus = 0
	m.loginInputs[2].Placeholder = "password"
	for i := range m.loginInputs {
		m.loginInputs[i].SetValue("")
		m.loginInputs[i].Blur()
	}
	m.loginInputs[0].Focus()
	return textinput.Blink
}

func (m *Model) openEditServerLogin(idx int, returnMode viewMode) tea.Cmd {
	if idx < 0 || idx >= len(m.cfg.Servers) {
		return nil
	}
	srv := m.cfg.Servers[idx]
	m.loginReturnMode = returnMode
	m.editingServerIdx = idx
	m.mode = viewLogin
	m.errMsg = ""
	m.statusMsg = i18n.T("st_srv_edit_form")
	m.loginFocus = 3 // focus alias directly for quick renaming
	m.loginInputs[0].SetValue(srv.URL)
	m.loginInputs[1].SetValue(srv.Username)
	m.loginInputs[2].SetValue("")
	m.loginInputs[2].Placeholder = "leave blank to keep token"
	alias := srv.Name
	if alias == srv.URL {
		alias = ""
	}
	m.loginInputs[3].SetValue(alias)
	m.loginInputs[4].SetValue(srv.UserAgent)
	for i := range m.loginInputs {
		m.loginInputs[i].Blur()
	}
	m.loginInputs[m.loginFocus].Focus()
	return textinput.Blink
}

func (m Model) switchToServer(srv config.ServerConfig) (tea.Model, tea.Cmd) {
	active := m.cfg.SetActiveServer(srv.DisplayName())
	if active == nil {
		return m, nil
	}
	_ = m.cfg.Save()
	sCopy := *active
	m.srv = &sCopy
	m.client = emby.NewClient(m.cfg, m.srv)
	m.resumeItems = nil
	m.libraries = nil
	m.searchItems = nil
	m.favoriteItems = nil
	m.subItems = nil
	m.seasons = nil
	m.episodes = nil
	m.mode = viewHome
	m.tab = tabResume
	m.resetCursor()
	m.homeCursor = 0
	m.homeScroll = 0
	m.loading = true
	m.errMsg = ""
	m.statusMsg = i18n.Tf("st_srv_switched", m.srv.DisplayName())
	return m, tea.Batch(m.loadResumeCmd(), m.loadLibrariesCmd())
}

func (m Model) cycleServer(delta int) (tea.Model, tea.Cmd) {
	n := len(m.cfg.Servers)
	if n <= 1 {
		return m, nil
	}
	cur := 0
	if m.srv != nil {
		for i, s := range m.cfg.Servers {
			if s.Name == m.srv.Name {
				cur = i
				break
			}
		}
	}
	next := (cur + delta + n) % n
	return m.switchToServer(m.cfg.Servers[next])
}

func (m Model) updateServers(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.editingGlobalUA {
		switch msg.String() {
		case "esc":
			m.editingGlobalUA = false
			m.uaInput.Blur()
			return m, nil
		case "enter":
			ua := strings.TrimSpace(m.uaInput.Value())
			if ua == "" {
				ua = m.cfg.ClientName + "/" + m.cfg.ClientVer
			}
			m.cfg.UserAgent = ua
			_ = m.cfg.Save()
			if m.srv != nil && m.client != nil && m.srv.UserAgent == "" {
				m.client.UserAgent = ua
			}
			m.editingGlobalUA = false
			m.uaInput.Blur()
			m.statusMsg = i18n.Tf("st_ua_saved", ua)
			return m, nil
		}
		var cmd tea.Cmd
		m.uaInput, cmd = m.uaInput.Update(msg)
		return m, cmd
	}

	// Total items = len(Servers) + 6 (+ Add, Global UA, Language, Default 60fps, Auto-Play Next, Clear Cache)
	addIdx := len(m.cfg.Servers)
	uaIdx := len(m.cfg.Servers) + 1
	langIdx := len(m.cfg.Servers) + 2
	interpIdx := len(m.cfg.Servers) + 3
	autoPlayIdx := len(m.cfg.Servers) + 4
	cacheIdx := len(m.cfg.Servers) + 5
	total := len(m.cfg.Servers) + 6

	openUA := func() (tea.Model, tea.Cmd) {
		m.editingGlobalUA = true
		m.uaInput.SetValue(m.cfg.UserAgent)
		m.uaInput.Focus()
		m.statusMsg = i18n.T("new_ua_prompt")
		return m, textinput.Blink
	}

	cycleLang := func() (tea.Model, tea.Cmd) {
		switch m.cfg.Language {
		case "auto", "":
			m.cfg.Language = "zh"
		case "zh":
			m.cfg.Language = "en"
		default:
			m.cfg.Language = "auto"
		}
		i18n.Init(m.cfg.Language)
		_ = m.cfg.Save()
		m.statusMsg = i18n.Tf("global_lang", i18n.DisplayName(m.cfg.Language))
		return m, nil
	}

	cycleInterp := func() (tea.Model, tea.Cmd) {
		switch m.cfg.InterpolationMode {
		case "oversample":
			m.cfg.InterpolationMode = "mitchell"
		case "mitchell":
			m.cfg.InterpolationMode = "off"
		default:
			m.cfg.InterpolationMode = "oversample"
		}
		_ = m.cfg.Save()
		m.statusMsg = i18n.Tf("global_interp", m.interpDisplayLabel())
		return m, nil
	}

	toggleAutoPlay := func() (tea.Model, tea.Cmd) {
		m.cfg.SetAutoPlayNext(!m.cfg.AutoPlayNextEnabled())
		_ = m.cfg.Save()
		m.statusMsg = i18n.Tf("global_autoplay_next", m.autoPlayDisplayLabel())
		return m, nil
	}

	clearCache := func() (tea.Model, tea.Cmd) {
		if m.client != nil {
			m.client.ClearCache("")
		}
		m.statusMsg = i18n.T("st_cache_cleared")
		return m, nil
	}

	switch msg.String() {
	case "q":
		return m, tea.Quit
	case "left", "h", "esc", "backspace":
		if m.srv != nil {
			m.mode = viewHome
			m.errMsg = ""
			m.statusMsg = ""
			return m, nil
		}
		return m, tea.Quit
	case "up", "k":
		if m.serverCursor > 0 {
			m.serverCursor--
		}
	case "down", "j":
		if m.serverCursor < total-1 {
			m.serverCursor++
		}
	case "a":
		return m, m.openAddServerLogin()
	case "u":
		return openUA()
	case "e":
		if m.serverCursor < len(m.cfg.Servers) {
			return m, m.openEditServerLogin(m.serverCursor, viewServers)
		}
		if m.serverCursor == uaIdx {
			return openUA()
		}
		if m.serverCursor == langIdx {
			return cycleLang()
		}
		if m.serverCursor == interpIdx {
			return cycleInterp()
		}
		if m.serverCursor == autoPlayIdx {
			return toggleAutoPlay()
		}
	case "d":
		if m.serverCursor < len(m.cfg.Servers) {
			target := m.cfg.Servers[m.serverCursor]
			wasActive := m.srv != nil && m.srv.DisplayName() == target.DisplayName()
			if m.cfg.RemoveServer(target.DisplayName()) {
				_ = m.cfg.Save()
				if m.serverCursor >= len(m.cfg.Servers) && m.serverCursor > 0 {
					m.serverCursor--
				}
				m.statusMsg = target.DisplayName()
				if len(m.cfg.Servers) == 0 {
					m.srv = nil
					m.client = nil
					return m, m.openAddServerLogin()
				}
				if wasActive {
					cur := m.cfg.CurrentServer()
					if cur != nil {
						sCopy := *cur
						m.srv = &sCopy
						m.client = emby.NewClient(m.cfg, m.srv)
					}
				}
			}
		}
	case "right", "l", "enter":
		if m.serverCursor == addIdx {
			return m, m.openAddServerLogin()
		}
		if m.serverCursor == uaIdx {
			return openUA()
		}
		if m.serverCursor == langIdx {
			return cycleLang()
		}
		if m.serverCursor == interpIdx {
			return cycleInterp()
		}
		if m.serverCursor == autoPlayIdx {
			return toggleAutoPlay()
		}
		if m.serverCursor == cacheIdx {
			return clearCache()
		}
		chosen := m.cfg.Servers[m.serverCursor]
		if m.srv != nil && m.srv.DisplayName() == chosen.DisplayName() && (len(m.resumeItems) > 0 || len(m.libraries) > 0) {
			m.mode = viewHome
			m.statusMsg = chosen.DisplayName()
			return m, nil
		}
		return m.switchToServer(chosen)
	}
	return m, nil
}

func (m Model) interpDisplayLabel() string {
	switch m.cfg.InterpolationMode {
	case "mitchell":
		return i18n.T("cfg_interp_mitchell")
	case "off":
		return i18n.T("cfg_interp_off")
	default:
		return i18n.T("cfg_interp_oversample")
	}
}

func (m Model) autoPlayDisplayLabel() string {
	if m.cfg.AutoPlayNextEnabled() {
		return i18n.T("cfg_on")
	}
	return i18n.T("cfg_off")
}

func (m Model) viewServersScreen() string {
	var b strings.Builder
	b.WriteString(selectedStyle.Render(i18n.T("servers_title")) + "\n\n")

	// Section 1: Servers
	b.WriteString(dimStyle.Render(i18n.T("sec_servers")) + "\n")
	for i, s := range m.cfg.Servers {
		disp := s.DisplayName()
		activeTag := ""
		if m.srv != nil && m.srv.DisplayName() == disp {
			activeTag = selectedStyle.Render(i18n.T("current_tag"))
		}
		meta := dimStyle.Render(fmt.Sprintf("  %s  (%s)", s.URL, s.Username))
		if i == m.serverCursor {
			b.WriteString(selectedStyle.Render("▸ "+disp) + activeTag + meta + "\n")
		} else {
			b.WriteString("  " + normalStyle.Render(disp) + activeTag + meta + "\n")
		}
	}

	addIdx := len(m.cfg.Servers)
	uaIdx := len(m.cfg.Servers) + 1
	langIdx := len(m.cfg.Servers) + 2
	interpIdx := len(m.cfg.Servers) + 3
	autoPlayIdx := len(m.cfg.Servers) + 4
	cacheIdx := len(m.cfg.Servers) + 5

	if m.serverCursor == addIdx {
		b.WriteString(selectedStyle.Render("▸ "+i18n.T("add_server")) + "\n")
	} else {
		b.WriteString("  " + normalStyle.Render(i18n.T("add_server")) + "\n")
	}

	// Section 2: General Settings
	b.WriteString("\n" + dimStyle.Render(i18n.T("sec_general")) + "\n")
	generalRows := []struct {
		idx  int
		text string
	}{
		{uaIdx, i18n.Tf("global_ua", m.cfg.UserAgent)},
		{langIdx, i18n.Tf("global_lang", i18n.DisplayName(m.cfg.Language))},
		{interpIdx, i18n.Tf("global_interp", m.interpDisplayLabel())},
		{autoPlayIdx, i18n.Tf("global_autoplay_next", m.autoPlayDisplayLabel())},
		{cacheIdx, i18n.T("clear_cache")},
	}
	for _, r := range generalRows {
		if m.serverCursor == r.idx {
			b.WriteString(selectedStyle.Render("▸ "+r.text) + "\n")
		} else {
			b.WriteString("  " + normalStyle.Render(r.text) + "\n")
		}
	}

	if m.editingGlobalUA {
		b.WriteString("\n" + selectedStyle.Render(i18n.T("new_ua_prompt")) + m.uaInput.View() + "\n")
	}

	// Section 3: About
	b.WriteString("\n" + dimStyle.Render(i18n.T("sec_about")) + "\n")
	b.WriteString("  " + dimStyle.Render(i18n.Tf("about_version", m.version)) + "\n")
	b.WriteString("  " + dimStyle.Render(i18n.Tf("about_github", RepoURL)) + "\n")

	b.WriteString("\n" + dimStyle.Render(i18n.T("servers_help")))
	return boxStyle.Render(b.String())
}

func (m Model) viewLoginScreen() string {
	var b strings.Builder
	if m.editingServerIdx >= 0 {
		b.WriteString(selectedStyle.Render(i18n.T("login_edit_title")) + "  " + dimStyle.Render(i18n.T("login_edit_hint")) + "\n\n")
	} else {
		b.WriteString(normalStyle.Render(i18n.T("login_add_title")) + "\n\n")
	}
	labels := []string{
		i18n.T("login_lbl_url"),
		i18n.T("login_lbl_user"),
		i18n.T("login_lbl_pass"),
		i18n.T("login_lbl_alias"),
		i18n.T("login_lbl_ua"),
	}
	for i, inp := range m.loginInputs {
		prefix := "  "
		if i == m.loginFocus {
			prefix = selectedStyle.Render("▸ ")
		}
		b.WriteString(prefix + dimStyle.Render(labels[i]) + " " + inp.View() + "\n")
	}
	b.WriteString("\n" + dimStyle.Render(i18n.T("login_help")))
	return boxStyle.Render(b.String())
}
