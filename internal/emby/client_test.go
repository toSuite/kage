package emby

import (
	"strings"
	"testing"

	"github.com/toSuite/kage/internal/config"
)

func TestBuildStreamURL(t *testing.T) {
	cfg := config.DefaultConfig()
	srv := &config.ServerConfig{
		URL:   "https://emby.example.com",
		Token: "secret-token",
	}
	c := NewClient(cfg, srv)

	// Relative DirectStreamUrl without api_key
	u1 := c.BuildStreamURL("123", MediaSource{
		ID:              "src1",
		DirectStreamURL: "/Videos/123/stream?Static=true",
	}, "sess1")
	if !strings.HasPrefix(u1, "https://emby.example.com/Videos/123/stream?Static=true") || !strings.Contains(u1, "api_key=secret-token") {
		t.Fatalf("unexpected direct stream url: %s", u1)
	}

	// Fallback standard stream url
	u2 := c.BuildStreamURL("456", MediaSource{ID: "src2"}, "sess2")
	if !strings.Contains(u2, "/Videos/456/stream?") || !strings.Contains(u2, "MediaSourceId=src2") || !strings.Contains(u2, "PlaySessionId=sess2") {
		t.Fatalf("unexpected fallback stream url: %s", u2)
	}
}

func TestItemDisplayTitle(t *testing.T) {
	ep := Item{
		Type:              "Episode",
		SeriesName:        "Test Show",
		ParentIndexNumber: 2,
		IndexNumber:       5,
		Name:              "Pilot",
	}
	if got := ep.DisplayTitle(); got != "Test Show S02E05 - Pilot" {
		t.Fatalf("unexpected episode title: %s", got)
	}

	mv := Item{
		Type:           "Movie",
		Name:           "Inception",
		ProductionYear: 2010,
	}
	if got := mv.DisplayTitle(); got != "Inception (2010)" {
		t.Fatalf("unexpected movie title: %s", got)
	}
}
