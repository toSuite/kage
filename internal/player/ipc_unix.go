//go:build !windows

package player

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func ipcPath(sessionID string) string {
	return filepath.Join(os.TempDir(), fmt.Sprintf("kage-%s.sock", sessionID))
}

func dialIPC(path string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("unix", path, timeout)
}

func cleanupIPC(path string) {
	_ = os.Remove(path)
}
