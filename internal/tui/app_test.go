package tui

import (
	"testing"

	"github.com/toSuite/kage/internal/config"
)

func TestViewsDoNotPanic(t *testing.T) {
	cfg := config.DefaultConfig()
	m := NewModel(cfg, true)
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
	m2 := NewModel(cfg, false)
	m2.tab = tabSearch
	if out := m2.View(); out == "" {
		t.Fatal("expected non-empty search view")
	}

	m2.openServerList()
	if out := m2.View(); out == "" {
		t.Fatal("expected non-empty servers view")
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
