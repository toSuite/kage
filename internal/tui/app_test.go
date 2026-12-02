package tui

import (
	"strings"
	"testing"

	"github.com/toSuite/kage/internal/config"
	"github.com/toSuite/kage/internal/emby"

	tea "github.com/charmbracelet/bubbletea"
)

func TestViewsDoNotPanic(t *testing.T) {
	cfg := config.DefaultConfig()
	m := NewModel(cfg, true, "v0.1.1")
	if out := m.View(); out == "" {
		t.Fatal("expected non-empty login view")
	}

	cfg.UpsertServer(config.ServerConfig{
		Name:     "demo",
		URL:      "https://emby.example.com",
		Username: "tester",
		UserID:   "u1",
		Token:    "tok",
	})
	m2 := NewModel(cfg, false, "v0.1.1")
	m2.tab = tabSearch
	if out := m2.View(); out == "" {
		t.Fatal("expected non-empty search view")
	}

	m2.openServerList()
	out := m2.View()
	if out == "" {
		t.Fatal("expected non-empty servers view")
	}
	if !strings.Contains(out, "v0.1.1") || !strings.Contains(out, RepoURL) {
		t.Fatalf("expected version and repo URL in settings view, got:\n%s", out)
	}
}

func TestParseYearRange(t *testing.T) {
	cases := []struct {
		in      string
		wantMin int
		wantMax int
		wantErr bool
	}{
		{"", 0, 0, false},
		{"1995-2005", 1995, 2005, false},
		{"2005-1995", 1995, 2005, false},
		{"2020-", 2020, 0, false},
		{"-1989", 0, 1989, false},
		{"2024", 2024, 2024, false},
		{"abc", 0, 0, true},
	}
	for _, tc := range cases {
		minY, maxY, err := parseYearRange(tc.in)
		if (err != nil) != tc.wantErr {
			t.Fatalf("parseYearRange(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
		}
		if minY != tc.wantMin || maxY != tc.wantMax {
			t.Fatalf("parseYearRange(%q) = (%d,%d), want (%d,%d)", tc.in, minY, maxY, tc.wantMin, tc.wantMax)
		}
	}
}

func TestSeriesBackReturnsToLibraryItems(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.UpsertServer(config.ServerConfig{
		Name:     "demo",
		URL:      "https://emby.example.com",
		Username: "tester",
		UserID:   "u1",
		Token:    "tok",
	})
	m := NewModel(cfg, false, "v0.1.1")

	// Start in viewLibraryItems at cursor 2, scroll 1
	m.mode = viewLibraryItems
	m.subTitle = "TV Shows"
	m.subItems = []emby.Item{
		{ID: "s1", Name: "Show 1", Type: "Series"},
		{ID: "s2", Name: "Show 2", Type: "Series"},
		{ID: "s3", Name: "Show 3", Type: "Series"},
	}
	m.cursor = 2
	m.scrollOffset = 1

	// Enter Series from viewLibraryItems
	next, _ := m.activateItem(m.subItems[2])
	m = next.(Model)

	// Case 1: Single-season series jumps directly into viewEpisodes
	m.seasons = []emby.Item{{ID: "sea1", Name: "Season 1", Type: "Season"}}
	m.episodes = []emby.Item{{ID: "ep1", Name: "Episode 1", Type: "Episode"}}
	m.mode = viewEpisodes
	m.subTitle = "Show 3 - Season 1"
	m.cursor = 0
	m.scrollOffset = 0

	next, _ = m.updateNavigation(tea.KeyMsg{Type: tea.KeyLeft})
	m = next.(Model)
	if m.mode != viewLibraryItems {
		t.Fatalf("single-season back mode = %v, want viewLibraryItems", m.mode)
	}
	if m.cursor != 2 || m.scrollOffset != 1 {
		t.Fatalf("single-season back cursor/scroll = (%d,%d), want (2,1)", m.cursor, m.scrollOffset)
	}
	if m.subTitle != "TV Shows" {
		t.Fatalf("single-season back subTitle = %q, want %q", m.subTitle, "TV Shows")
	}

	// Case 2: Multi-season series: viewEpisodes -> viewSeasons -> viewLibraryItems
	next, _ = m.activateItem(m.subItems[2])
	m = next.(Model)
	m.seasons = []emby.Item{
		{ID: "sea1", Name: "Season 1", Type: "Season"},
		{ID: "sea2", Name: "Season 2", Type: "Season"},
	}
	m.mode = viewSeasons
	m.subTitle = "Show 3"
	m.cursor = 1
	m.scrollOffset = 0

	next, _ = m.activateItem(m.seasons[1])
	m = next.(Model)
	m.mode = viewEpisodes
	m.subTitle = "Show 3 - Season 2"

	// First left -> viewSeasons
	next, _ = m.updateNavigation(tea.KeyMsg{Type: tea.KeyLeft})
	m = next.(Model)
	if m.mode != viewSeasons || m.cursor != 1 || m.subTitle != "Show 3" {
		t.Fatalf("multi-season first back = (mode=%v, cursor=%d, title=%q), want (viewSeasons, 1, Show 3)", m.mode, m.cursor, m.subTitle)
	}

	// Second left -> viewLibraryItems
	next, _ = m.updateNavigation(tea.KeyMsg{Type: tea.KeyLeft})
	m = next.(Model)
	if m.mode != viewLibraryItems || m.cursor != 2 || m.scrollOffset != 1 || m.subTitle != "TV Shows" {
		t.Fatalf("multi-season second back = (mode=%v, cursor=%d, scroll=%d, title=%q)", m.mode, m.cursor, m.scrollOffset, m.subTitle)
	}
}

func TestNextUpCountdownAndCancel(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.UpsertServer(config.ServerConfig{
		Name:     "demo",
		URL:      "https://emby.example.com",
		Username: "tester",
		UserID:   "u1",
		Token:    "tok",
	})
	m := NewModel(cfg, false, "v0.1.2")
	m.returnMode = viewHome
	prev := emby.Item{ID: "ep1", Name: "Ep 1", Type: "Episode", SeriesID: "s1"}
	nextEp := emby.Item{ID: "ep2", Name: "Ep 2", Type: "Episode", SeriesID: "s1"}
	m.playingItem = prev

	// Next episode loaded -> enters viewNextUp with 5s countdown
	updated, cmd := m.Update(nextEpisodeLoadedMsg{prev: prev, next: &nextEp})
	m = updated.(Model)
	if m.mode != viewNextUp || m.nextUpCountdown != 5 || m.nextUpItem == nil || m.nextUpItem.ID != "ep2" {
		t.Fatalf("expected viewNextUp with 5s countdown, got mode=%v countdown=%d item=%+v", m.mode, m.nextUpCountdown, m.nextUpItem)
	}
	if cmd == nil {
		t.Fatal("expected tick cmd")
	}
	if out := m.View(); !strings.Contains(out, "Ep 2") {
		t.Fatalf("expected next episode title in viewNextUp, got:\n%s", out)
	}

	// Tick decrements countdown
	updated, _ = m.Update(nextUpTickMsg{seq: m.nextUpSeq})
	m = updated.(Model)
	if m.nextUpCountdown != 4 {
		t.Fatalf("expected countdown=4, got %d", m.nextUpCountdown)
	}

	// Esc cancels and returns to viewHome
	updated, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = updated.(Model)
	if m.mode != viewHome || m.nextUpItem != nil {
		t.Fatalf("expected cancel to return to viewHome, got mode=%v item=%+v", m.mode, m.nextUpItem)
	}
}
