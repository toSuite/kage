package emby

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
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

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestGetNextEpisode(t *testing.T) {
	cfg := config.DefaultConfig()
	srv := &config.ServerConfig{URL: "https://emby.example.com", UserID: "u1", Token: "tok"}
	c := NewClient(cfg, srv)
	c.Cache = nil
	c.HTTP = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if !strings.HasSuffix(r.URL.Path, "/Shows/series1/Episodes") {
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader("not found")),
					Header:     make(http.Header),
				}, nil
			}
			items := []Item{
				{ID: "ep1", Name: "Ep 1", Type: "Episode", SeriesID: "series1"},
				{ID: "ep2", Name: "Ep 2", Type: "Episode", SeriesID: "series1"},
			}
			var buf bytes.Buffer
			_ = json.NewEncoder(&buf).Encode(ItemsResponse{Items: items, TotalRecordCount: len(items)})
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(&buf),
				Header:     http.Header{"Content-Type": []string{"application/json"}},
			}, nil
		}),
	}

	next, err := c.GetNextEpisode(context.Background(), Item{ID: "ep1", Type: "Episode", SeriesID: "series1"})
	if err != nil {
		t.Fatalf("GetNextEpisode error: %v", err)
	}
	if next == nil || next.ID != "ep2" {
		t.Fatalf("expected ep2, got %+v", next)
	}

	none, err := c.GetNextEpisode(context.Background(), Item{ID: "ep2", Type: "Episode", SeriesID: "series1"})
	if err != nil {
		t.Fatalf("GetNextEpisode last ep error: %v", err)
	}
	if none != nil {
		t.Fatalf("expected nil after last episode, got %+v", none)
	}
}
