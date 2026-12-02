package emby

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/toSuite/kage/internal/config"
	"github.com/toSuite/kage/internal/i18n"
)

const TicksPerSecond int64 = 10_000_000

type Client struct {
	BaseURL    string
	Token      string
	UserID     string
	DeviceID   string
	DeviceName string
	ClientName string
	ClientVer  string
	UserAgent  string
	HTTP       *http.Client
	Cache      *DiskCache
}

func NewClient(cfg *config.Config, srv *config.ServerConfig) *Client {
	clientName := cfg.ClientName
	if srv.ClientName != "" {
		clientName = srv.ClientName
	}
	ua := cfg.UserAgent
	if srv.UserAgent != "" {
		ua = srv.UserAgent
	}
	baseURL := strings.TrimRight(srv.URL, "/")
	return &Client{
		BaseURL:    baseURL,
		Token:      srv.Token,
		UserID:     srv.UserID,
		DeviceID:   cfg.DeviceID,
		DeviceName: cfg.DeviceName,
		ClientName: clientName,
		ClientVer:  cfg.ClientVer,
		UserAgent:  ua,
		HTTP: &http.Client{
			Timeout: 20 * time.Second,
		},
		Cache: NewDiskCache(baseURL + "|" + srv.UserID),
	}
}

func (c *Client) ClearCache(namespace string) {
	if c.Cache != nil {
		c.Cache.ClearNamespace(namespace)
	}
}

func (c *Client) authHeader() string {
	h := fmt.Sprintf(
		`MediaBrowser Client="%s", Device="%s", DeviceId="%s", Version="%s"`,
		c.ClientName, c.DeviceName, c.DeviceID, c.ClientVer,
	)
	if c.Token != "" {
		h += fmt.Sprintf(`, Token="%s"`, c.Token)
	}
	return h
}

func (c *Client) doJSON(ctx context.Context, method, path string, query url.Values, body any, out any) error {
	fullURL := c.BaseURL + path
	if len(query) > 0 {
		fullURL += "?" + query.Encode()
	}

	var reqBody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = bytes.NewReader(b)
	}

	req, err := http.NewRequestWithContext(ctx, method, fullURL, reqBody)
	if err != nil {
		return err
	}
	req.Header.Set("X-Emby-Authorization", c.authHeader())
	req.Header.Set("Authorization", c.authHeader())
	req.Header.Set("User-Agent", c.UserAgent)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("X-Emby-Token", c.Token)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := strings.TrimSpace(string(raw))
		if len(msg) > 200 {
			msg = msg[:200] + "..."
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, msg)
	}
	if out != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, out); err != nil {
			return fmt.Errorf("parse JSON failed: %w", err)
		}
	}
	return nil
}

type AuthResponse struct {
	User struct {
		ID   string `json:"Id"`
		Name string `json:"Name"`
	} `json:"User"`
	AccessToken string `json:"AccessToken"`
	ServerID    string `json:"ServerId"`
}

func (c *Client) AuthenticateByName(ctx context.Context, username, password string) (*AuthResponse, error) {
	payload := map[string]string{
		"Username": username,
		"Pw":       password,
	}
	var res AuthResponse
	if err := c.doJSON(ctx, http.MethodPost, "/emby/Users/AuthenticateByName", nil, payload, &res); err != nil {
		// Fallback without /emby prefix (Jellyfin / root-mounted Emby)
		if err2 := c.doJSON(ctx, http.MethodPost, "/Users/AuthenticateByName", nil, payload, &res); err2 != nil {
			return nil, fmt.Errorf("login failed: %w", err2)
		}
	}
	c.Token = res.AccessToken
	c.UserID = res.User.ID
	return &res, nil
}

type UserData struct {
	PlaybackPositionTicks int64   `json:"PlaybackPositionTicks"`
	PlayedPercentage      float64 `json:"PlayedPercentage"`
	Played                bool    `json:"Played"`
	PlayCount             int     `json:"PlayCount"`
	UnplayedItemCount     int     `json:"UnplayedItemCount"`
	IsFavorite            bool    `json:"IsFavorite"`
}

type MediaStream struct {
	Index        int    `json:"Index"`
	Type         string `json:"Type"`
	Codec        string `json:"Codec"`
	Language     string `json:"Language"`
	DisplayTitle string `json:"DisplayTitle"`
	Title        string `json:"Title"`
	Channels     int    `json:"Channels"`
	Width        int    `json:"Width"`
	Height       int    `json:"Height"`
	IsDefault    bool   `json:"IsDefault"`
	IsExternal   bool   `json:"IsExternal"`
	DeliveryURL  string `json:"DeliveryUrl"`
}

func (s MediaStream) Label() string {
	if s.DisplayTitle != "" {
		if s.IsExternal {
			return s.DisplayTitle + " " + i18n.T("tag_external")
		}
		return s.DisplayTitle
	}
	var parts []string
	if s.Title != "" {
		parts = append(parts, s.Title)
	}
	if s.Language != "" {
		parts = append(parts, strings.ToUpper(s.Language))
	}
	if s.Codec != "" {
		parts = append(parts, strings.ToUpper(s.Codec))
	}
	if s.Channels > 0 {
		parts = append(parts, fmt.Sprintf("%dch", s.Channels))
	}
	if s.IsExternal {
		parts = append(parts, i18n.T("tag_external"))
	}
	if len(parts) == 0 {
		return fmt.Sprintf("Track #%d", s.Index)
	}
	return strings.Join(parts, " · ")
}

type MediaSource struct {
	ID                   string        `json:"Id"`
	Name                 string        `json:"Name"`
	Container            string        `json:"Container"`
	Size                 int64         `json:"Size"`
	Bitrate              int64         `json:"Bitrate"`
	DirectStreamURL      string        `json:"DirectStreamUrl"`
	SupportsDirectPlay   bool          `json:"SupportsDirectPlay"`
	SupportsDirectStream bool          `json:"SupportsDirectStream"`
	MediaStreams         []MediaStream `json:"MediaStreams"`
}

func (ms MediaSource) DisplayLabel() string {
	var tags []string
	for _, st := range ms.MediaStreams {
		if st.Type == "Video" {
			if st.Height > 0 {
				tags = append(tags, fmt.Sprintf("%dp", st.Height))
			}
			if st.Codec != "" {
				tags = append(tags, strings.ToUpper(st.Codec))
			}
			break
		}
	}
	if ms.Size > 0 {
		gb := float64(ms.Size) / (1024 * 1024 * 1024)
		if gb >= 1.0 {
			tags = append(tags, fmt.Sprintf("%.2f GB", gb))
		} else {
			mb := float64(ms.Size) / (1024 * 1024)
			tags = append(tags, fmt.Sprintf("%.0f MB", mb))
		}
	} else if ms.Bitrate > 0 {
		tags = append(tags, fmt.Sprintf("%.1f Mbps", float64(ms.Bitrate)/1_000_000))
	}
	name := ms.Name
	if name == "" {
		name = ms.ID
	}
	if len(tags) > 0 {
		return fmt.Sprintf("%s  [%s]", name, strings.Join(tags, " · "))
	}
	return name
}

func (ms MediaSource) AudioStreams() []MediaStream {
	var out []MediaStream
	for _, st := range ms.MediaStreams {
		if st.Type == "Audio" {
			out = append(out, st)
		}
	}
	return out
}

func (ms MediaSource) SubtitleStreams() []MediaStream {
	var out []MediaStream
	for _, st := range ms.MediaStreams {
		if st.Type == "Subtitle" {
			out = append(out, st)
		}
	}
	return out
}

// MPVAudioID returns the 1-based MPV --aid index for the given audio stream, or 0 if not embedded.
func (ms MediaSource) MPVAudioID(target MediaStream) int {
	n := 0
	for _, st := range ms.MediaStreams {
		if st.Type == "Audio" && !st.IsExternal {
			n++
			if st.Index == target.Index {
				return n
			}
		}
	}
	return 0
}

// MPVSubtitleID returns the 1-based MPV --sid index for an embedded subtitle stream, or 0 if external/not found.
func (ms MediaSource) MPVSubtitleID(target MediaStream) int {
	if target.IsExternal {
		return 0
	}
	n := 0
	for _, st := range ms.MediaStreams {
		if st.Type == "Subtitle" && !st.IsExternal {
			n++
			if st.Index == target.Index {
				return n
			}
		}
	}
	return 0
}

type Item struct {
	ID                string        `json:"Id"`
	Name              string        `json:"Name"`
	OriginalTitle     string        `json:"OriginalTitle"`
	Type              string        `json:"Type"`
	SeriesName        string        `json:"SeriesName"`
	SeriesID          string        `json:"SeriesId"`
	SeasonName        string        `json:"SeasonName"`
	IndexNumber       int           `json:"IndexNumber"`
	ParentIndexNumber int           `json:"ParentIndexNumber"`
	ProductionYear    int           `json:"ProductionYear"`
	PremiereDate      string        `json:"PremiereDate"`
	CommunityRating   float64       `json:"CommunityRating"`
	Genres            []string      `json:"Genres"`
	RunTimeTicks      int64         `json:"RunTimeTicks"`
	Overview          string        `json:"Overview"`
	CollectionType    string        `json:"CollectionType"`
	UserData          UserData      `json:"UserData"`
	MediaSources      []MediaSource `json:"MediaSources"`
}

func (it Item) Year() int {
	if it.ProductionYear > 0 {
		return it.ProductionYear
	}
	if len(it.PremiereDate) >= 4 {
		if y, err := strconv.Atoi(it.PremiereDate[:4]); err == nil && y > 1900 {
			return y
		}
	}
	return 0
}

func (it Item) RatingString() string {
	if it.CommunityRating > 0 {
		return fmt.Sprintf("★%.1f", it.CommunityRating)
	}
	return ""
}

func (it Item) BaseTitle() string {
	switch it.Type {
	case "Episode":
		prefix := ""
		if it.SeriesName != "" {
			prefix = it.SeriesName + " "
		}
		return fmt.Sprintf("%sS%02dE%02d - %s", prefix, it.ParentIndexNumber, it.IndexNumber, it.Name)
	case "Series":
		return it.Name + " " + i18n.T("tag_series")
	case "BoxSet":
		return it.Name + " " + i18n.T("tag_boxset")
	default:
		return it.Name
	}
}

func (it Item) DisplayTitle() string {
	year := it.Year()
	rating := it.RatingString()
	suffix := ""
	if rating != "" {
		suffix = " " + rating
	}

	switch it.Type {
	case "Episode":
		prefix := ""
		if it.SeriesName != "" {
			prefix = it.SeriesName + " "
		}
		return fmt.Sprintf("%sS%02dE%02d - %s", prefix, it.ParentIndexNumber, it.IndexNumber, it.Name)
	case "Movie":
		if year > 0 {
			return fmt.Sprintf("%s (%d)%s", it.Name, year, suffix)
		}
		return it.Name + suffix
	case "Series":
		if year > 0 {
			return fmt.Sprintf("%s (%d) %s%s", it.Name, year, i18n.T("tag_series"), suffix)
		}
		return it.Name + " " + i18n.T("tag_series") + suffix
	case "BoxSet":
		return it.Name + " " + i18n.T("tag_boxset")
	default:
		if year > 0 {
			return fmt.Sprintf("%s (%d)%s", it.Name, year, suffix)
		}
		return it.Name + suffix
	}
}

func (it Item) ProgressString() string {
	if it.UserData.PlaybackPositionTicks > 0 {
		pos := time.Duration(it.UserData.PlaybackPositionTicks/TicksPerSecond) * time.Second
		if it.RunTimeTicks > 0 {
			total := time.Duration(it.RunTimeTicks/TicksPerSecond) * time.Second
			return fmt.Sprintf("%s / %s", formatDur(pos), formatDur(total))
		}
		return formatDur(pos)
	}
	if it.RunTimeTicks > 0 {
		total := time.Duration(it.RunTimeTicks/TicksPerSecond) * time.Second
		return formatDur(total)
	}
	return ""
}

func formatDur(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%02d:%02d", m, s)
}

type ItemsResponse struct {
	Items            []Item `json:"Items"`
	TotalRecordCount int    `json:"TotalRecordCount"`
}

func (c *Client) GetLibraries(ctx context.Context) ([]Item, error) {
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("views", "all", &res) {
		return res.Items, nil
	}
	path := fmt.Sprintf("/Users/%s/Views", c.UserID)
	if err := c.doJSON(ctx, http.MethodGet, path, nil, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("views", "all", TTLLibraries, res)
	}
	return res.Items, nil
}

const defaultItemFields = "Overview,UserData,ProductionYear,PremiereDate,OriginalTitle,CommunityRating,Genres"

func (c *Client) GetResumeItems(ctx context.Context, limit int) ([]Item, error) {
	cacheKey := strconv.Itoa(limit)
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("resume", cacheKey, &res) {
		return res.Items, nil
	}
	q := url.Values{
		"Recursive":  {"true"},
		"Limit":      {strconv.Itoa(limit)},
		"MediaTypes": {"Video"},
		"Fields":     {defaultItemFields + ",MediaSources"},
	}
	path := fmt.Sprintf("/Users/%s/Items/Resume", c.UserID)
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("resume", cacheKey, TTLResume, res)
	}
	return res.Items, nil
}

func (c *Client) GetFavoriteItems(ctx context.Context, limit int) ([]Item, error) {
	cacheKey := strconv.Itoa(limit)
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("favorites", cacheKey, &res) {
		return res.Items, nil
	}
	q := url.Values{
		"Filters":          {"IsFavorite"},
		"Recursive":        {"true"},
		"IncludeItemTypes": {"Movie,Series,BoxSet,Episode,Video"},
		"SortBy":           {"DateCreated,SortName"},
		"SortOrder":        {"Descending"},
		"Limit":            {strconv.Itoa(limit)},
		"Fields":           {defaultItemFields},
	}
	path := fmt.Sprintf("/Users/%s/Items", c.UserID)
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("favorites", cacheKey, TTLFavorites, res)
	}
	return res.Items, nil
}

func (c *Client) SetFavorite(ctx context.Context, itemID string, favorite bool) error {
	path := fmt.Sprintf("/Users/%s/FavoriteItems/%s", c.UserID, itemID)
	method := http.MethodPost
	if !favorite {
		method = http.MethodDelete
	}
	if err := c.doJSON(ctx, method, path, nil, nil, nil); err != nil {
		return err
	}
	c.ClearCache("favorites")
	return nil
}

type LibraryQueryOptions struct {
	ParentID        string
	SortBy          string
	SortOrder       string
	StartIndex      int
	Limit           int
	MinPremiereDate string // YYYY-MM-DD
	MaxPremiereDate string // YYYY-MM-DD
	Genre           string
}

func (c *Client) GetLibraryItemsPage(ctx context.Context, opts LibraryQueryOptions) (*ItemsResponse, error) {
	if opts.SortBy == "" {
		opts.SortBy = "DateCreated,SortName"
	}
	if opts.SortOrder == "" {
		opts.SortOrder = "Descending"
	}
	if opts.Limit <= 0 {
		opts.Limit = 50
	}
	cacheKey := fmt.Sprintf("%s|%s|%s|%d|%d|%s|%s|%s",
		opts.ParentID, opts.SortBy, opts.SortOrder, opts.StartIndex, opts.Limit, opts.MinPremiereDate, opts.MaxPremiereDate, opts.Genre)
	var res ItemsResponse
	if opts.SortBy != "Random" && c.Cache != nil && c.Cache.GetJSON("libpage", cacheKey, &res) {
		return &res, nil
	}

	q := url.Values{
		"ParentId":         {opts.ParentID},
		"Recursive":        {"true"},
		"IncludeItemTypes": {"Movie,Series,Video"},
		"SortBy":           {opts.SortBy},
		"SortOrder":        {opts.SortOrder},
		"StartIndex":       {strconv.Itoa(opts.StartIndex)},
		"Limit":            {strconv.Itoa(opts.Limit)},
		"Fields":           {defaultItemFields},
	}
	if opts.MinPremiereDate != "" {
		q.Set("MinPremiereDate", opts.MinPremiereDate)
	}
	if opts.MaxPremiereDate != "" {
		q.Set("MaxPremiereDate", opts.MaxPremiereDate)
	}
	if opts.Genre != "" {
		q.Set("Genres", opts.Genre)
	}
	path := fmt.Sprintf("/Users/%s/Items", c.UserID)
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &res); err != nil {
		return nil, err
	}
	if opts.SortBy != "Random" && c.Cache != nil {
		c.Cache.SetJSON("libpage", cacheKey, TTLLibPage, res)
	}
	return &res, nil
}

func (c *Client) GetLibraryItems(ctx context.Context, parentID string, limit int) ([]Item, error) {
	res, err := c.GetLibraryItemsPage(ctx, LibraryQueryOptions{
		ParentID: parentID,
		Limit:    limit,
	})
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}

func (c *Client) Search(ctx context.Context, keyword string, limit int) ([]Item, error) {
	cacheKey := strings.ToLower(strings.TrimSpace(keyword)) + "|" + strconv.Itoa(limit)
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("search", cacheKey, &res) {
		return res.Items, nil
	}
	q := url.Values{
		"SearchTerm":       {keyword},
		"Recursive":        {"true"},
		"IncludeItemTypes": {"Movie,Series,BoxSet,Video"},
		"Limit":            {strconv.Itoa(limit)},
		"Fields":           {defaultItemFields},
	}
	path := fmt.Sprintf("/Users/%s/Items", c.UserID)
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("search", cacheKey, TTLSearch, res)
	}
	return res.Items, nil
}

func (c *Client) GetSeasons(ctx context.Context, seriesID string) ([]Item, error) {
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("seasons", seriesID, &res) {
		return res.Items, nil
	}
	q := url.Values{
		"UserId": {c.UserID},
		"Fields": {"UserData"},
	}
	path := fmt.Sprintf("/Shows/%s/Seasons", seriesID)
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("seasons", seriesID, TTLSeasons, res)
	}
	return res.Items, nil
}

func (c *Client) GetEpisodes(ctx context.Context, seriesID, seasonID string) ([]Item, error) {
	cacheKey := seriesID + "|" + seasonID
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("episodes", cacheKey, &res) {
		return res.Items, nil
	}
	q := url.Values{
		"UserId": {c.UserID},
		"Fields": {"Overview,UserData,MediaSources"},
	}
	if seasonID != "" {
		q.Set("SeasonId", seasonID)
	}
	path := fmt.Sprintf("/Shows/%s/Episodes", seriesID)
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("episodes", cacheKey, TTLSeasons, res)
	}
	return res.Items, nil
}

// GetNextEpisode returns the episode immediately following current within the same series
// (including across season boundaries), or nil if current is the last episode.
func (c *Client) GetNextEpisode(ctx context.Context, current Item) (*Item, error) {
	if current.Type != "Episode" || current.SeriesID == "" {
		return nil, nil
	}
	findAfter := func(items []Item) *Item {
		for i, it := range items {
			if it.ID == current.ID && i+1 < len(items) {
				next := items[i+1]
				return &next
			}
		}
		return nil
	}

	// Fast path: ask Emby/Jellyfin for adjacent episodes only.
	q := url.Values{
		"UserId":     {c.UserID},
		"AdjacentTo": {current.ID},
		"Fields":     {"Overview,UserData,MediaSources"},
	}
	path := fmt.Sprintf("/Shows/%s/Episodes", current.SeriesID)
	var adj ItemsResponse
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &adj); err == nil {
		if next := findAfter(adj.Items); next != nil {
			return next, nil
		}
	}

	// Fallback: fetch full series episode list (cached) and locate successor.
	all, err := c.GetEpisodes(ctx, current.SeriesID, "")
	if err != nil {
		return nil, err
	}
	return findAfter(all), nil
}

func (c *Client) GetSimilarItems(ctx context.Context, itemID string, limit int) ([]Item, error) {
	if limit <= 0 {
		limit = 20
	}
	cacheKey := fmt.Sprintf("%s|%d", itemID, limit)
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("similar", cacheKey, &res) {
		return res.Items, nil
	}
	q := url.Values{
		"UserId": {c.UserID},
		"Limit":  {strconv.Itoa(limit)},
		"Fields": {defaultItemFields},
	}
	path := fmt.Sprintf("/Items/%s/Similar", itemID)
	if err := c.doJSON(ctx, http.MethodGet, path, q, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("similar", cacheKey, TTLSeasons, res)
	}
	return res.Items, nil
}

func (c *Client) GetGenres(ctx context.Context, parentID string) ([]Item, error) {
	cacheKey := parentID
	if cacheKey == "" {
		cacheKey = "all"
	}
	var res ItemsResponse
	if c.Cache != nil && c.Cache.GetJSON("genres", cacheKey, &res) {
		return res.Items, nil
	}
	q := url.Values{
		"UserId":    {c.UserID},
		"Recursive": {"true"},
		"SortBy":    {"SortName"},
		"SortOrder": {"Ascending"},
	}
	if parentID != "" {
		q.Set("ParentId", parentID)
	}
	if err := c.doJSON(ctx, http.MethodGet, "/Genres", q, nil, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("genres", cacheKey, TTLLibraries, res)
	}
	return res.Items, nil
}

type PlaybackInfoResponse struct {
	MediaSources  []MediaSource `json:"MediaSources"`
	PlaySessionID string        `json:"PlaySessionId"`
}

// GetPlaybackInfo always fetches fresh playback session & stream URLs (never cached) for actual playback.
func (c *Client) GetPlaybackInfo(ctx context.Context, itemID string) (*PlaybackInfoResponse, error) {
	q := url.Values{
		"UserId":             {c.UserID},
		"AutoOpenLiveStream": {"true"},
	}
	// Standard permissive DirectPlay profile so Emby returns direct stream/302 URL without transcoding
	body := map[string]any{
		"UserId": c.UserID,
		"DeviceProfile": map[string]any{
			"MaxStreamingBitrate": 140000000,
			"DirectPlayProfiles": []map[string]any{
				{"Type": "Video"},
				{"Type": "Audio"},
			},
		},
	}
	var res PlaybackInfoResponse
	path := fmt.Sprintf("/Items/%s/PlaybackInfo", itemID)
	if err := c.doJSON(ctx, http.MethodPost, path, q, body, &res); err != nil {
		return nil, err
	}
	if c.Cache != nil {
		c.Cache.SetJSON("playinfo", itemID, TTLSeasons, res)
	}
	return &res, nil
}

// GetPlaybackInfoCached returns cached media sources/streams metadata (7-day TTL) for browsing the detail screen.
func (c *Client) GetPlaybackInfoCached(ctx context.Context, itemID string) (*PlaybackInfoResponse, error) {
	var res PlaybackInfoResponse
	if c.Cache != nil && c.Cache.GetJSON("playinfo", itemID, &res) && len(res.MediaSources) > 0 {
		return &res, nil
	}
	return c.GetPlaybackInfo(ctx, itemID)
}

func (c *Client) BuildStreamURL(itemID string, source MediaSource, playSessionID string) string {
	if source.DirectStreamURL != "" {
		u := source.DirectStreamURL
		if strings.HasPrefix(u, "/") {
			u = c.BaseURL + u
		}
		if !strings.Contains(u, "api_key=") {
			sep := "?"
			if strings.Contains(u, "?") {
				sep = "&"
			}
			u += sep + "api_key=" + url.QueryEscape(c.Token)
		}
		return u
	}
	q := url.Values{
		"Static":        {"true"},
		"MediaSourceId": {source.ID},
		"PlaySessionId": {playSessionID},
		"DeviceId":      {c.DeviceID},
		"api_key":       {c.Token},
	}
	return fmt.Sprintf("%s/Videos/%s/stream?%s", c.BaseURL, itemID, q.Encode())
}

func (c *Client) BuildSubtitleURL(itemID, mediaSourceID string, sub MediaStream) string {
	if sub.DeliveryURL != "" {
		u := sub.DeliveryURL
		if strings.HasPrefix(u, "/") {
			u = c.BaseURL + u
		}
		if !strings.Contains(u, "api_key=") {
			sep := "?"
			if strings.Contains(u, "?") {
				sep = "&"
			}
			u += sep + "api_key=" + url.QueryEscape(c.Token)
		}
		return u
	}
	ext := strings.ToLower(sub.Codec)
	if ext == "" || ext == "subrip" {
		ext = "srt"
	}
	return fmt.Sprintf("%s/Videos/%s/%s/Subtitles/%d/Stream.%s?api_key=%s",
		c.BaseURL, itemID, mediaSourceID, sub.Index, ext, url.QueryEscape(c.Token))
}

func (c *Client) FetchPrimaryImage(ctx context.Context, item Item) ([]byte, error) {
	ids := []string{item.ID}
	if item.SeriesID != "" && item.SeriesID != item.ID {
		ids = append(ids, item.SeriesID)
	}
	for _, id := range ids {
		if c.Cache != nil {
			if data, ok := c.Cache.GetBytes("poster", id, TTLPoster); ok {
				return data, nil
			}
		}
	}
	var lastErr error
	for _, id := range ids {
		q := url.Values{
			"maxWidth": {"400"},
			"quality":  {"85"},
			"format":   {"jpg"},
		}
		if c.Token != "" {
			q.Set("api_key", c.Token)
		}
		fullURL := fmt.Sprintf("%s/Items/%s/Images/Primary?%s", c.BaseURL, id, q.Encode())
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("X-Emby-Authorization", c.authHeader())
		req.Header.Set("User-Agent", c.UserAgent)
		if c.Token != "" {
			req.Header.Set("X-Emby-Token", c.Token)
		}
		resp, err := c.HTTP.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		data, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 300 && readErr == nil && len(data) > 0 {
			if c.Cache != nil {
				c.Cache.SetBytes("poster", id, data)
			}
			return data, nil
		}
		lastErr = fmt.Errorf("image HTTP %d", resp.StatusCode)
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no cover image available")
	}
	return nil, lastErr
}
