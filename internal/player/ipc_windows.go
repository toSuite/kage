//go:build windows

package player

import (
	"fmt"
	"net"
	"time"

	"github.com/Microsoft/go-winio"
)

func ipcPath(sessionID string) string {
	return fmt.Sprintf(`\\.\pipe\kage-%s`, sessionID)
}

func dialIPC(path string, timeout time.Duration) (net.Conn, error) {
	return winio.DialPipe(path, &timeout)
}

func cleanupIPC(_ string) {}
