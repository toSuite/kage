package emby

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	TTLPoster    = 30 * 24 * time.Hour // 30 days
	TTLLibraries = 7 * 24 * time.Hour  // 7 days
	TTLSeasons   = 7 * 24 * time.Hour  // 7 days
	TTLLibPage   = 3 * 24 * time.Hour  // 3 days
	TTLSearch    = 3 * 24 * time.Hour  // 3 days
	TTLFavorites = 24 * time.Hour      // 1 day
	TTLResume    = 30 * time.Second    // 30 seconds (keep cross-device sync fresh)
)

type diskCacheEntry struct {
	ExpiresAt time.Time       `json:"expires_at"`
	Data      json.RawMessage `json:"data"`
}

type DiskCache struct {
	dir string
	mu  sync.RWMutex
}

func NewDiskCache(serverKey string) *DiskCache {
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	h := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(serverKey))))
	dir := filepath.Join(base, "kage", "cache", hex.EncodeToString(h[:8]))
	_ = os.MkdirAll(dir, 0o700)
	return &DiskCache{dir: dir}
}

func (dc *DiskCache) keyPath(namespace, key, ext string) string {
	h := sha256.Sum256([]byte(key))
	name := namespace + "_" + hex.EncodeToString(h[:12]) + ext
	return filepath.Join(dc.dir, name)
}

func (dc *DiskCache) GetJSON(namespace, key string, out any) bool {
	if dc == nil {
		return false
	}
	dc.mu.RLock()
	p := dc.keyPath(namespace, key, ".json")
	raw, err := os.ReadFile(p)
	dc.mu.RUnlock()
	if err != nil {
		return false
	}
	var entry diskCacheEntry
	if err := json.Unmarshal(raw, &entry); err != nil {
		return false
	}
	if time.Now().After(entry.ExpiresAt) {
		return false
	}
	if err := json.Unmarshal(entry.Data, out); err != nil {
		return false
	}
	return true
}

func (dc *DiskCache) SetJSON(namespace, key string, ttl time.Duration, val any) {
	if dc == nil || ttl <= 0 {
		return
	}
	data, err := json.Marshal(val)
	if err != nil {
		return
	}
	entry := diskCacheEntry{
		ExpiresAt: time.Now().Add(ttl),
		Data:      data,
	}
	raw, err := json.Marshal(entry)
	if err != nil {
		return
	}
	dc.mu.Lock()
	defer dc.mu.Unlock()
	_ = os.MkdirAll(dc.dir, 0o700)
	_ = os.WriteFile(dc.keyPath(namespace, key, ".json"), raw, 0o600)
}

func (dc *DiskCache) GetBytes(namespace, key string, ttl time.Duration) ([]byte, bool) {
	if dc == nil {
		return nil, false
	}
	dc.mu.RLock()
	p := dc.keyPath(namespace, key, ".bin")
	info, err := os.Stat(p)
	if err != nil || time.Since(info.ModTime()) > ttl {
		dc.mu.RUnlock()
		return nil, false
	}
	data, err := os.ReadFile(p)
	dc.mu.RUnlock()
	if err != nil || len(data) == 0 {
		return nil, false
	}
	return data, true
}

func (dc *DiskCache) SetBytes(namespace, key string, data []byte) {
	if dc == nil || len(data) == 0 {
		return
	}
	dc.mu.Lock()
	defer dc.mu.Unlock()
	_ = os.MkdirAll(dc.dir, 0o700)
	_ = os.WriteFile(dc.keyPath(namespace, key, ".bin"), data, 0o600)
}

// ClearNamespace deletes cached entries matching the given namespace prefix (empty clears all JSON except posters).
func (dc *DiskCache) ClearNamespace(namespace string) {
	if dc == nil {
		return
	}
	dc.mu.Lock()
	defer dc.mu.Unlock()
	entries, err := os.ReadDir(dc.dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if namespace == "" {
			if strings.HasSuffix(name, ".json") {
				_ = os.Remove(filepath.Join(dc.dir, name))
			}
		} else if strings.HasPrefix(name, namespace+"_") {
			_ = os.Remove(filepath.Join(dc.dir, name))
		}
	}
}
