package emby

import (
	"context"
	"net/http"
)

type PlaybackState struct {
	ItemID        string `json:"ItemId"`
	MediaSourceID string `json:"MediaSourceId"`
	PlaySessionID string `json:"PlaySessionId"`
	PositionTicks int64  `json:"PositionTicks"`
	IsPaused      bool   `json:"IsPaused"`
	IsMuted       bool   `json:"IsMuted"`
	PlayMethod    string `json:"PlayMethod"`
	CanSeek       bool   `json:"CanSeek"`
	EventName     string `json:"EventName,omitempty"`
}

func (c *Client) ReportPlaying(ctx context.Context, st PlaybackState) error {
	if st.PlayMethod == "" {
		st.PlayMethod = "DirectStream"
	}
	st.CanSeek = true
	return c.doJSON(ctx, http.MethodPost, "/Sessions/Playing", nil, st, nil)
}

func (c *Client) ReportProgress(ctx context.Context, st PlaybackState) error {
	if st.PlayMethod == "" {
		st.PlayMethod = "DirectStream"
	}
	st.CanSeek = true
	if st.EventName == "" {
		st.EventName = "TimeUpdate"
	}
	return c.doJSON(ctx, http.MethodPost, "/Sessions/Playing/Progress", nil, st, nil)
}

func (c *Client) ReportStopped(ctx context.Context, st PlaybackState) error {
	if st.PlayMethod == "" {
		st.PlayMethod = "DirectStream"
	}
	return c.doJSON(ctx, http.MethodPost, "/Sessions/Playing/Stopped", nil, st, nil)
}
