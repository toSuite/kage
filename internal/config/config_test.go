package config

import "testing"

func TestServerManagementAndLibraryFilters(t *testing.T) {
	cfg := DefaultConfig()

	cfg.UpsertServer(ServerConfig{
		Name:     "Home",
		URL:      "https://home.example.com/",
		Username: "alice",
		Token:    "tok1",
	})
	cfg.UpsertServer(ServerConfig{
		Name:     "",
		URL:      "https://second.example.com",
		Username: "bob",
		Token:    "tok2",
	})

	if len(cfg.Servers) != 2 {
		t.Fatalf("expected 2 servers, got %d", len(cfg.Servers))
	}
	if cfg.Servers[0].URL != "https://home.example.com" {
		t.Fatalf("expected trailing slash trimmed, got %s", cfg.Servers[0].URL)
	}
	if cfg.Servers[1].DisplayName() != "https://second.example.com" {
		t.Fatalf("expected URL fallback DisplayName, got %s", cfg.Servers[1].DisplayName())
	}

	// Set & read per-library filter
	want := LibraryFilter{SortIdx: 2, SortDesc: true, MinYear: 1990, MaxYear: 1999, Genre: "Sci-Fi"}
	cfg.SetLibraryFilter("Home", "lib-movies", want)
	got, ok := cfg.GetLibraryFilter("Home", "lib-movies")
	if !ok || got != want {
		t.Fatalf("GetLibraryFilter got (%+v, %v), want (%+v, true)", got, ok, want)
	}

	// Update server alias in-place
	updated := cfg.Servers[1]
	updated.Name = "Backup"
	if !cfg.UpdateServerAt(1, updated) {
		t.Fatal("expected UpdateServerAt to succeed")
	}
	if cfg.Servers[1].DisplayName() != "Backup" {
		t.Fatalf("expected updated alias Backup, got %s", cfg.Servers[1].DisplayName())
	}

	// Remove active server falls back to remaining server
	if !cfg.RemoveServer("Backup") {
		t.Fatal("expected RemoveServer to succeed")
	}
	if cur := cfg.CurrentServer(); cur == nil || cur.DisplayName() != "Home" {
		t.Fatalf("expected active server fallback to Home, got %+v", cur)
	}
}
