package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type LibraryFilter struct {
	SortIdx  int    `json:"sort_idx"`
	SortDesc bool   `json:"sort_desc"`
	MinYear  int    `json:"min_year,omitempty"`
	MaxYear  int    `json:"max_year,omitempty"`
	Genre    string `json:"genre,omitempty"`
}

type ServerConfig struct {
	Name           string                   `json:"name"`
	URL            string                   `json:"url"`
	Username       string                   `json:"username"`
	UserID         string                   `json:"user_id"`
	Token          string                   `json:"token"`
	ServerID       string                   `json:"server_id,omitempty"`
	ClientName     string                   `json:"client_name,omitempty"`
	UserAgent      string                   `json:"user_agent,omitempty"`
	LibraryFilters map[string]LibraryFilter `json:"library_filters,omitempty"`
}

func (s ServerConfig) DisplayName() string {
	if strings.TrimSpace(s.Name) != "" {
		return strings.TrimSpace(s.Name)
	}
	return s.URL
}

type Config struct {
	DeviceID            string         `json:"device_id"`
	DeviceName          string         `json:"device_name"`
	ClientName          string         `json:"client_name"`
	ClientVer           string         `json:"client_version"`
	UserAgent           string         `json:"user_agent"`
	MPVPath             string         `json:"mpv_path,omitempty"`
	MPVExtraArgs        []string       `json:"mpv_extra_args,omitempty"`
	InterpolationMode   string         `json:"interpolation_mode,omitempty"` // "oversample", "mitchell", "off"
	DisableAutoPlayNext bool           `json:"disable_auto_play_next,omitempty"`
	Language            string         `json:"language,omitempty"` // "auto", "zh", "en"
	HeartbeatSec        int            `json:"heartbeat_sec"`
	ActiveServer        string         `json:"active_server"`
	Servers             []ServerConfig `json:"servers"`
}

func (c *Config) AutoPlayNextEnabled() bool {
	return !c.DisableAutoPlayNext
}

func (c *Config) SetAutoPlayNext(enabled bool) {
	c.DisableAutoPlayNext = !enabled
}

func ConfigPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kage", "config.json"), nil
}

func legacyConfigPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "emby-cli", "config.json")
}

func DefaultConfig() *Config {
	host, err := os.Hostname()
	if err != nil || strings.TrimSpace(host) == "" {
		host = "Desktop"
	}
	return &Config{
		DeviceID:          uuid.NewString(),
		DeviceName:        host,
		ClientName:        "kage",
		ClientVer:         "0.1.0",
		UserAgent:         "kage/0.1.0",
		InterpolationMode: "oversample",
		Language:          "auto",
		HeartbeatSec:      10,
		Servers:           []ServerConfig{},
	}
}

func Load() (*Config, error) {
	path, err := ConfigPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// Seamless one-time migration from legacy emby-cli config if present
			if leg := legacyConfigPath(); leg != "" {
				if legData, err2 := os.ReadFile(leg); err2 == nil && len(legData) > 0 {
					data = legData
					err = nil
					_ = os.MkdirAll(filepath.Dir(path), 0o700)
					_ = os.WriteFile(path, legData, 0o600)
				}
			}
		}
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				cfg := DefaultConfig()
				_ = cfg.Save()
				return cfg, nil
			}
			return nil, err
		}
	}
	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	if cfg.DeviceID == "" {
		cfg.DeviceID = uuid.NewString()
	}
	if cfg.ClientName == "" {
		cfg.ClientName = "kage"
	}
	if cfg.ClientVer == "" {
		cfg.ClientVer = "0.1.0"
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = cfg.ClientName + "/" + cfg.ClientVer
	}
	if cfg.HeartbeatSec <= 0 {
		cfg.HeartbeatSec = 10
	}
	if cfg.InterpolationMode == "" {
		cfg.InterpolationMode = "oversample"
	}
	if cfg.Language == "" {
		cfg.Language = "auto"
	}
	return cfg, nil
}

func (c *Config) Save() error {
	path, err := ConfigPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

func (c *Config) UpsertServer(srv ServerConfig) {
	srv.URL = strings.TrimRight(strings.TrimSpace(srv.URL), "/")
	srv.Name = strings.TrimSpace(srv.Name)
	key := srv.DisplayName()
	for i := range c.Servers {
		if c.Servers[i].DisplayName() == key || (c.Servers[i].URL == srv.URL && c.Servers[i].Username == srv.Username) {
			c.Servers[i] = srv
			c.ActiveServer = srv.DisplayName()
			return
		}
	}
	c.Servers = append(c.Servers, srv)
	c.ActiveServer = srv.DisplayName()
}

func (c *Config) UpdateServerAt(idx int, srv ServerConfig) bool {
	if idx < 0 || idx >= len(c.Servers) {
		return false
	}
	oldKey := c.Servers[idx].DisplayName()
	srv.URL = strings.TrimRight(strings.TrimSpace(srv.URL), "/")
	srv.Name = strings.TrimSpace(srv.Name)
	c.Servers[idx] = srv
	if c.ActiveServer == oldKey || c.ActiveServer == c.Servers[idx].URL {
		c.ActiveServer = srv.DisplayName()
	}
	return true
}

func (c *Config) CurrentServer() *ServerConfig {
	if len(c.Servers) == 0 {
		return nil
	}
	for i := range c.Servers {
		if c.Servers[i].DisplayName() == c.ActiveServer || c.Servers[i].Name == c.ActiveServer || c.Servers[i].URL == c.ActiveServer {
			return &c.Servers[i]
		}
	}
	return &c.Servers[0]
}

func (c *Config) SetActiveServer(key string) *ServerConfig {
	for i := range c.Servers {
		if c.Servers[i].DisplayName() == key || c.Servers[i].Name == key || c.Servers[i].URL == key {
			c.ActiveServer = c.Servers[i].DisplayName()
			return &c.Servers[i]
		}
	}
	return nil
}

func (c *Config) RemoveServer(key string) bool {
	idx := -1
	for i := range c.Servers {
		if c.Servers[i].DisplayName() == key || c.Servers[i].Name == key || c.Servers[i].URL == key {
			idx = i
			break
		}
	}
	if idx == -1 {
		return false
	}
	removedKey := c.Servers[idx].DisplayName()
	c.Servers = append(c.Servers[:idx], c.Servers[idx+1:]...)
	if c.ActiveServer == removedKey || c.ActiveServer == key {
		if len(c.Servers) > 0 {
			c.ActiveServer = c.Servers[0].DisplayName()
		} else {
			c.ActiveServer = ""
		}
	}
	return true
}

func (c *Config) GetLibraryFilter(serverKey, libraryID string) (LibraryFilter, bool) {
	for i := range c.Servers {
		s := &c.Servers[i]
		if s.DisplayName() == serverKey || s.Name == serverKey || s.URL == serverKey {
			if s.LibraryFilters == nil {
				return LibraryFilter{}, false
			}
			f, ok := s.LibraryFilters[libraryID]
			return f, ok
		}
	}
	return LibraryFilter{}, false
}

func (c *Config) SetLibraryFilter(serverKey, libraryID string, f LibraryFilter) {
	if libraryID == "" {
		return
	}
	for i := range c.Servers {
		s := &c.Servers[i]
		if s.DisplayName() == serverKey || s.Name == serverKey || s.URL == serverKey {
			if s.LibraryFilters == nil {
				s.LibraryFilters = make(map[string]LibraryFilter)
			}
			s.LibraryFilters[libraryID] = f
			return
		}
	}
}
