package player

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/toSuite/kage/internal/emby"
	"github.com/toSuite/kage/internal/i18n"
)

type PlayOptions struct {
	MPVPath           string
	ExtraArgs         []string
	StreamURL         string
	Title             string
	UserAgent         string
	StartTicks        int64
	RunTimeTicks      int64
	ItemID            string
	MediaSourceID     string
	PlaySessionID     string
	HeartbeatSec      int
	InterpolationMode string // "oversample", "mitchell", "off"
	AudioTrackID      int    // > 0 sets --aid=<N>
	SubtitleTrackID   int    // > 0 sets --sid=<N>, < 0 sets --sid=no
	ExternalSubURL    string // non-empty adds --sub-file=<url>
	OnStatus          func(msg string)
}

type PlayResult struct {
	LastPositionTicks int64
	Completed         bool
}

func FindMPV(preferred string) (string, error) {
	if preferred != "" {
		if _, err := os.Stat(preferred); err == nil {
			return preferred, nil
		}
		if p, err := exec.LookPath(preferred); err == nil {
			return p, nil
		}
	}
	if p, err := exec.LookPath("mpv"); err == nil {
		return p, nil
	}
	if runtime.GOOS == "windows" {
		home, _ := os.UserHomeDir()
		candidates := []string{
			filepath.Join(home, `tools\mpv\mpv.exe`),
			filepath.Join(home, `AppData\Local\Microsoft\WinGet\Links\mpv.exe`),
			filepath.Join(home, `scoop\shims\mpv.exe`),
			`C:\Program Files\mpv\mpv.exe`,
		}
		for _, c := range candidates {
			if _, err := os.Stat(c); err == nil {
				return c, nil
			}
		}
		pkgGlob := filepath.Join(home, `AppData\Local\Microsoft\WinGet\Packages\shinchiro.mpv*\mpv.exe`)
		if matches, _ := filepath.Glob(pkgGlob); len(matches) > 0 {
			return matches[0], nil
		}
	}
	return "", fmt.Errorf("%s", i18n.T("mpv_not_found"))
}

func defaultHwdec() string {
	switch runtime.GOOS {
	case "windows":
		return "d3d11va"
	case "darwin":
		return "videotoolbox"
	default:
		return "auto-safe"
	}
}

type ipcClient struct {
	conn   net.Conn
	reader *bufio.Reader
	mu     sync.Mutex
	reqID  int
}

func newIPCClient(conn net.Conn) *ipcClient {
	return &ipcClient{
		conn:   conn,
		reader: bufio.NewReader(conn),
	}
}

func (ic *ipcClient) getProperty(prop string) (any, error) {
	ic.mu.Lock()
	defer ic.mu.Unlock()

	ic.reqID++
	id := ic.reqID
	cmd := map[string]any{
		"command":    []any{"get_property", prop},
		"request_id": id,
	}
	b, _ := json.Marshal(cmd)
	b = append(b, '\n')

	_ = ic.conn.SetDeadline(time.Now().Add(1500 * time.Millisecond))
	if _, err := ic.conn.Write(b); err != nil {
		return nil, err
	}

	for i := 0; i < 32; i++ {
		line, err := ic.reader.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		var resp struct {
			Data      any    `json:"data"`
			RequestID int    `json:"request_id"`
			Error     string `json:"error"`
		}
		if err := json.Unmarshal(line, &resp); err != nil {
			continue
		}
		if resp.RequestID == id {
			if resp.Error != "" && resp.Error != "success" {
				return nil, fmt.Errorf("mpv: %s", resp.Error)
			}
			return resp.Data, nil
		}
	}
	return nil, fmt.Errorf("mpv ipc response timeout")
}

func (ic *ipcClient) Close() {
	_ = ic.conn.Close()
}

func formatSpeed(bps float64) string {
	if bps >= 1024*1024 {
		return fmt.Sprintf("%.2f MB/s", bps/(1024*1024))
	}
	if bps >= 1024 {
		return fmt.Sprintf("%.0f KB/s", bps/1024)
	}
	if bps > 0 {
		return fmt.Sprintf("%.0f B/s", bps)
	}
	return ""
}

func PlayAndTrack(ctx context.Context, client *emby.Client, opts PlayOptions) (*PlayResult, error) {
	mpvBin, err := FindMPV(opts.MPVPath)
	if err != nil {
		return nil, err
	}

	sessionTag := strconv.FormatInt(time.Now().UnixNano(), 36)
	sock := ipcPath(sessionTag)
	defer cleanupIPC(sock)

	args := []string{
		"--input-ipc-server=" + sock,
		"--hwdec=" + defaultHwdec(),
		"--force-media-title=" + opts.Title,
		"--force-window=immediate",
		"--keep-open=no",
	}
	if opts.InterpolationMode == "oversample" || opts.InterpolationMode == "mitchell" {
		args = append(args,
			"--video-sync=display-resample",
			"--interpolation",
			"--tscale="+opts.InterpolationMode,
		)
	}
	if opts.UserAgent != "" {
		args = append(args, "--user-agent="+opts.UserAgent)
	}
	if opts.StartTicks > 5*emby.TicksPerSecond {
		startSec := float64(opts.StartTicks) / float64(emby.TicksPerSecond)
		args = append(args, fmt.Sprintf("--start=%.1f", startSec))
	}
	if opts.AudioTrackID > 0 {
		args = append(args, fmt.Sprintf("--aid=%d", opts.AudioTrackID))
	}
	if opts.ExternalSubURL != "" {
		args = append(args, "--sub-file="+opts.ExternalSubURL)
	} else if opts.SubtitleTrackID > 0 {
		args = append(args, fmt.Sprintf("--sid=%d", opts.SubtitleTrackID))
	} else if opts.SubtitleTrackID < 0 {
		args = append(args, "--sid=no")
	}
	if len(opts.ExtraArgs) > 0 {
		args = append(args, opts.ExtraArgs...)
	}
	args = append(args, opts.StreamURL)

	cmd := exec.CommandContext(ctx, mpvBin, args...)
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf(i18n.T("mpv_start_err"), err)
	}

	report := func(msg string) {
		if opts.OnStatus != nil {
			opts.OnStatus(msg)
		}
	}

	baseState := emby.PlaybackState{
		ItemID:        opts.ItemID,
		MediaSourceID: opts.MediaSourceID,
		PlaySessionID: opts.PlaySessionID,
		PositionTicks: opts.StartTicks,
		PlayMethod:    "DirectStream",
	}

	_ = client.ReportPlaying(ctx, baseState)
	report(i18n.T("mpv_started"))

	interval := opts.HeartbeatSec
	if interval <= 0 {
		interval = 10
	}

	doneCh := make(chan error, 1)
	go func() {
		doneCh <- cmd.Wait()
	}()

	var ipc *ipcClient
	connectIPC := func() *ipcClient {
		if ipc != nil {
			return ipc
		}
		conn, err := dialIPC(sock, 300*time.Millisecond)
		if err != nil {
			return nil
		}
		ipc = newIPCClient(conn)
		return ipc
	}

	lastPosTicks := opts.StartTicks
	isPaused := false
	hasStartedFrame := false
	startTime := time.Now()
	lastHeartbeat := time.Now()

	uiTicker := time.NewTicker(1 * time.Second)
	defer uiTicker.Stop()

	pollStatus := func(sendHeartbeat bool) {
		ic := connectIPC()
		if ic == nil {
			elapsed := int(time.Since(startTime).Seconds())
			report(i18n.Tf("mpv_connecting", elapsed))
			return
		}

		var gotPos bool
		if v, err := ic.getProperty("time-pos"); err == nil {
			if sec, ok := v.(float64); ok && sec >= 0 {
				lastPosTicks = int64(sec * float64(emby.TicksPerSecond))
				gotPos = true
				hasStartedFrame = true
			}
		} else if strings.Contains(err.Error(), "EOF") || strings.Contains(err.Error(), "closed") {
			ic.Close()
			ipc = nil
			return
		}

		if p, err := ic.getProperty("pause"); err == nil {
			if b, ok := p.(bool); ok {
				isPaused = b
			}
		}

		var pausedForCache bool
		if v, err := ic.getProperty("paused-for-cache"); err == nil {
			if b, ok := v.(bool); ok {
				pausedForCache = b
			}
		}

		var bufPct float64
		if v, err := ic.getProperty("cache-buffering-state"); err == nil {
			if f, ok := v.(float64); ok {
				bufPct = f
			}
		}

		var cacheDur float64
		if v, err := ic.getProperty("demuxer-cache-duration"); err == nil {
			if f, ok := v.(float64); ok && f >= 0 {
				cacheDur = f
			}
		}

		var speedBps float64
		if v, err := ic.getProperty("cache-speed"); err == nil {
			if f, ok := v.(float64); ok && f > 0 {
				speedBps = f
			}
		}

		speedStr := formatSpeed(speedBps)
		var netParts []string
		if cacheDur > 0 {
			netParts = append(netParts, i18n.Tf("mpv_cached_dur", cacheDur))
		}
		if speedStr != "" {
			netParts = append(netParts, i18n.Tf("mpv_speed", speedStr))
		}
		netInfo := ""
		if len(netParts) > 0 {
			netInfo = " (" + strings.Join(netParts, " | ") + ")"
		}

		sec := lastPosTicks / emby.TicksPerSecond
		timeStr := fmt.Sprintf("%02d:%02d", sec/60, sec%60)

		switch {
		case !hasStartedFrame || !gotPos:
			elapsed := int(time.Since(startTime).Seconds())
			if bufPct > 0 && bufPct < 100 {
				report(i18n.Tf("mpv_first_frame_pct", bufPct, elapsed, netInfo))
			} else {
				report(i18n.Tf("mpv_first_frame", elapsed, netInfo))
			}
		case pausedForCache:
			report(i18n.Tf("mpv_buffering", bufPct, timeStr, netInfo))
		case isPaused:
			report(i18n.Tf("mpv_paused", timeStr, netInfo))
		default:
			report(i18n.Tf("mpv_playing", timeStr, netInfo))
		}

		if sendHeartbeat {
			st := baseState
			st.PositionTicks = lastPosTicks
			st.IsPaused = isPaused || pausedForCache
			_ = client.ReportProgress(ctx, st)
			lastHeartbeat = time.Now()
		}
	}

loop:
	for {
		select {
		case <-doneCh:
			break loop
		case <-uiTicker.C:
			due := time.Since(lastHeartbeat) >= time.Duration(interval)*time.Second
			pollStatus(due)
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			break loop
		}
	}

	if ipc != nil {
		ipc.Close()
	}

	stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	finalState := baseState
	finalState.PositionTicks = lastPosTicks
	finalState.IsPaused = false
	_ = client.ReportStopped(stopCtx, finalState)
	report(i18n.T("mpv_stopped"))

	completed := false
	if opts.RunTimeTicks > 0 && float64(lastPosTicks)/float64(opts.RunTimeTicks) >= 0.90 {
		completed = true
	}

	return &PlayResult{
		LastPositionTicks: lastPosTicks,
		Completed:         completed,
	}, nil
}
