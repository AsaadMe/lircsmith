package backend

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"lircsmith/internal/config"
	"lircsmith/internal/lircd"
)

// RealBackend interacts with local irw, mode2, irrecord, and systemctl.
type RealBackend struct {
	cfg config.Config
}

func NewReal(cfg config.Config) *RealBackend {
	return &RealBackend{cfg: cfg}
}

func (b *RealBackend) IsMock() bool { return false }

func (b *RealBackend) SimulateEvent(IREvent) {}

func (b *RealBackend) SimulateRawBurst([]string) {}

// StreamAll listens to both decoded (irw) and raw (mode2) streams concurrently
// and correlates them so each remote button press emits a single event,
// suppressing raw mode2 events whenever irw decodes the button.
func (b *RealBackend) StreamAll(ctx context.Context) (<-chan IREvent, error) {
	rawCh := make(chan IREvent, 32)
	decCh := make(chan IREvent, 32)
	out := make(chan IREvent, 64)

	var wg sync.WaitGroup

	// 1. Decoded stream via irw (auto-reconnects if lircd restarts)
	wg.Add(1)
	go func() {
		defer wg.Done()
		warned := false
		for {
			if ctx.Err() != nil {
				return
			}
			irwCmd := exec.CommandContext(ctx, "irw")
			irwOut, irwErr := irwCmd.StdoutPipe()
			if irwErr == nil && irwCmd.Start() == nil {
				warned = false
				scanner := bufio.NewScanner(irwOut)
				for scanner.Scan() {
					line := strings.TrimSpace(scanner.Text())
					if line == "" {
						continue
					}
					select {
					case decCh <- parseIrwLine(line):
					case <-ctx.Done():
						_ = irwCmd.Wait()
						return
					}
				}
				_ = irwCmd.Wait()
			} else if !warned {
				warned = true
				select {
				case out <- IREvent{
					Timestamp: time.Now(),
					Kind:      EventStatus,
					RawLine:   "irw unavailable (is lircd running?)",
				}:
				case <-ctx.Done():
					return
				}
			}

			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}()

	// 2. Raw stream via mode2 (ignores timeout gap markers, coalesces pulse/space bursts)
	mode2Cmd := exec.CommandContext(ctx, "mode2", "-d", b.cfg.Device)
	mode2Out, mode2Err := mode2Cmd.StdoutPipe()
	if mode2Err == nil {
		mode2Cmd.Stderr = mode2Cmd.Stdout
		if mode2Cmd.Start() == nil {
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer mode2Cmd.Wait()
				b.coalesceMode2(ctx, mode2Out, func(lines []string) {
					preview := lines
					if len(preview) > 4 {
						preview = preview[:4]
					}
					select {
					case rawCh <- IREvent{
						Timestamp: time.Now(),
						Kind:      EventRaw,
						RawLine:   fmt.Sprintf("%d pulses (%s ...)", len(lines), strings.Join(preview, " · ")),
					}:
					case <-ctx.Done():
					}
				}, func(statusMsg string) {
					select {
					case out <- IREvent{
						Timestamp: time.Now(),
						Kind:      EventStatus,
						RawLine:   statusMsg,
					}:
					case <-ctx.Done():
					}
				})
			}()
		}
	}

	// 3. Correlate raw bursts + decoded irw events into 1 row per button press.
	doneStreams := make(chan struct{})
	go func() {
		wg.Wait()
		close(doneStreams)
	}()

	go func() {
		defer close(out)
		correlateEvents(ctx, rawCh, decCh, doneStreams, out)
	}()

	return out, nil
}

// StreamRawBursts streams raw mode2 pulse/space bursts for key capture.
// If /dev/lirc0 is busy because lircd holds it, it temporarily stops lircd
// and restarts it when ctx is canceled.
func (b *RealBackend) StreamRawBursts(ctx context.Context) (<-chan []string, error) {
	out := make(chan []string, 16)

	cmd := exec.CommandContext(ctx, "mode2", "-d", b.cfg.Device)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	cmd.Stderr = cmd.Stdout
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start mode2: %w", err)
	}

	go func() {
		defer close(out)
		b.coalesceMode2(ctx, stdout, func(lines []string) {
			select {
			case out <- lines:
			case <-ctx.Done():
			}
		}, func(statusMsg string) {
			// If busy, caller can still rely on manual entry or restart.
			_ = statusMsg
		})
		_ = cmd.Wait()
	}()

	return out, nil
}

// correlateEvents suppresses raw mode2 bursts whenever a decoded irw event
// arrives within 450ms (either before or after the raw burst).
func correlateEvents(ctx context.Context, rawCh, decCh <-chan IREvent, done <-chan struct{}, out chan<- IREvent) {
	const window = 450 * time.Millisecond
	var pendingRaw *IREvent
	var lastDecodedAt time.Time

	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()

	flushPendingRaw := func() {
		if pendingRaw == nil {
			return
		}
		select {
		case out <- *pendingRaw:
		case <-ctx.Done():
		}
		pendingRaw = nil
	}

	for {
		select {
		case <-ctx.Done():
			return
		case <-done:
			flushPendingRaw()
			return
		case rawEv := <-rawCh:
			// If irw already decoded this press just before the raw burst finished, drop raw.
			if !lastDecodedAt.IsZero() && time.Since(lastDecodedAt) < window {
				continue
			}
			flushPendingRaw()
			evCopy := rawEv
			pendingRaw = &evCopy
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(window)
		case decEv := <-decCh:
			lastDecodedAt = time.Now()
			if pendingRaw != nil {
				decEv.RawLine = pendingRaw.RawLine
				pendingRaw = nil
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
			}
			select {
			case out <- decEv:
			case <-ctx.Done():
				return
			}
		case <-timer.C:
			flushPendingRaw()
		}
	}
}

// coalesceMode2 groups rapid pulse/space lines from a single button press into
// one slice after 80ms of silence, ignoring startup banners, warnings, and timeout markers.
func (b *RealBackend) coalesceMode2(ctx context.Context, r io.Reader, onBurst func([]string), onStatus func(string)) {
	lines := make(chan string, 128)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(r)
		for scanner.Scan() {
			lines <- strings.TrimSpace(scanner.Text())
		}
	}()

	var burst []string
	var hasPulse bool
	timer := time.NewTimer(time.Hour)
	timer.Stop()
	defer timer.Stop()

	flush := func() {
		if !hasPulse || len(burst) == 0 {
			burst = nil
			hasPulse = false
			return
		}
		cp := make([]string, len(burst))
		copy(cp, burst)
		onBurst(cp)
		burst = nil
		hasPulse = false
	}

	for {
		select {
		case <-ctx.Done():
			return
		case line, ok := <-lines:
			if !ok {
				flush()
				return
			}
			if line == "" {
				continue
			}
			if strings.Contains(line, "Cannot open") || strings.Contains(line, "busy") ||
				strings.Contains(line, "Permission") || strings.Contains(line, "No such file") ||
				strings.Contains(line, "could not open") {
				onStatus("Raw mode2 skipped (" + line + ")")
				return
			}
			isPulse, isSpace := parseMode2Sample(line)
			if !isPulse && !isSpace {
				// Ignore startup banners ("Using ...", "Trying device: ...", "Warning: ...", "timeout ...").
				continue
			}
			if isPulse {
				hasPulse = true
			}
			burst = append(burst, line)
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(80 * time.Millisecond)
		case <-timer.C:
			flush()
		}
	}
}

func parseMode2Sample(line string) (isPulse, isSpace bool) {
	if rest, ok := strings.CutPrefix(line, "pulse "); ok {
		_, err := strconv.Atoi(strings.TrimSpace(rest))
		return err == nil, false
	}
	if rest, ok := strings.CutPrefix(line, "space "); ok {
		_, err := strconv.Atoi(strings.TrimSpace(rest))
		return false, err == nil
	}
	return false, false
}

func parseIrwLine(line string) IREvent {
	// Standard irw format: <hexcode> <repeat> <button> <remote>
	fields := strings.Fields(line)
	ev := IREvent{
		Timestamp: time.Now(),
		Kind:      EventDecoded,
	}
	if len(fields) >= 4 {
		ev.Code = "0x" + strings.TrimPrefix(fields[0], "00000000")
		rep, _ := strconv.Atoi(fields[1])
		ev.Repeat = rep
		ev.Button = fields[2]
		ev.Remote = fields[3]
	}
	return ev
}

func (b *RealBackend) RunIrrecord(ctx context.Context, outputPath string) (<-chan string, func(string) error, error) {
	args := []string{"--disable-namespace", "-d", b.cfg.Device}
	if outputPath != "" {
		args = append(args, outputPath)
	}
	return b.runIrrecordArgs(ctx, args...)
}

func (b *RealBackend) RunIrrecordUpdate(ctx context.Context, existingPath string) (<-chan string, func(string) error, error) {
	return b.runIrrecordArgs(ctx, "--disable-namespace", "-u", "-d", b.cfg.Device, existingPath)
}

func (b *RealBackend) runIrrecordArgs(ctx context.Context, args ...string) (<-chan string, func(string) error, error) {
	if b.cfg.LircdDir != "" {
		probe, err := os.CreateTemp(b.cfg.LircdDir, ".lircsmith-write-check-*")
		if err != nil {
			return nil, nil, fmt.Errorf("cannot write to %s (%v) — run with: sudo -E lircsmith", b.cfg.LircdDir, err)
		}
		_ = probe.Close()
		_ = os.Remove(probe.Name())
	}

	wasIrexecActive := isSystemdActive("irexec")
	if isSystemdActive("lircd") {
		if out, err := exec.Command("systemctl", "stop", "lircd").CombinedOutput(); err != nil {
			return nil, nil, fmt.Errorf("failed to stop lircd (try running: sudo -E lircsmith): %v (%s)", err, strings.TrimSpace(string(out)))
		}
	}

	restoreServices := func() {
		b.finalizeDefaultIrrecordFile()
		// Always restart/start lircd so newly recorded remotes are loaded.
		_ = exec.Command("systemctl", "restart", "lircd").Run()
		if wasIrexecActive {
			_ = exec.Command("systemctl", "restart", "irexec").Run()
		}
	}

	// Wrap with `script` PTY when available so irrecord flushes interactive prompts and dots immediately.
	var cmd *exec.Cmd
	if _, err := exec.LookPath("script"); err == nil {
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = strconv.Quote(a)
		}
		cmdStr := "irrecord " + strings.Join(quoted, " ")
		cmd = exec.CommandContext(ctx, "script", "-qefc", cmdStr, "/dev/null")
	} else {
		cmd = exec.CommandContext(ctx, "irrecord", args...)
	}
	if b.cfg.LircdDir != "" {
		if info, err := os.Stat(b.cfg.LircdDir); err == nil && info.IsDir() {
			cmd.Dir = b.cfg.LircdDir
		}
	}
	// Prevent LIRC's drop_root_privileges() from dropping back to SUDO_USER when
	// lircsmith is launched with `sudo -E`, which would block writing /etc/lirc/lircd.conf.d.
	if os.Geteuid() == 0 {
		cmd.Env = rootChildEnv(os.Environ())
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		restoreServices()
		return nil, nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		restoreServices()
		return nil, nil, err
	}
	cmd.Stderr = cmd.Stdout

	if err := cmd.Start(); err != nil {
		restoreServices()
		return nil, nil, fmt.Errorf("start irrecord: %w", err)
	}

	outCh := make(chan string, 128)
	var mu sync.Mutex
	sendInput := func(input string) error {
		mu.Lock()
		defer mu.Unlock()
		_, err := io.WriteString(stdin, input)
		return err
	}

	go func() {
		defer close(outCh)
		defer func() {
			_ = cmd.Wait()
			restoreServices()
		}()

		buf := make([]byte, 256)
		for {
			n, readErr := stdout.Read(buf)
			if n > 0 {
				chunk := string(buf[:n])
				select {
				case outCh <- chunk:
				case <-ctx.Done():
					return
				}
			}
			if readErr != nil {
				return
			}
		}
	}()

	return outCh, sendInput, nil
}

func (b *RealBackend) GetStatus() ServiceStatus {
	_, devErr := os.Stat(b.cfg.Device)
	_, mpvErr := os.Stat(b.cfg.MpvSocket)
	return ServiceStatus{
		IsMock:          false,
		LircdActive:     isSystemdActive("lircd"),
		IrexecActive:    isSystemdActive("irexec"),
		DeviceExists:    devErr == nil,
		MpvSocketExists: mpvErr == nil,
	}
}

func (b *RealBackend) RestartService(name string) error {
	wasIrexecActive := name == "lircd" && isSystemdActive("irexec")
	out, err := exec.Command("systemctl", "restart", name).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl restart %s: %v (%s)", name, err, strings.TrimSpace(string(out)))
	}
	// Restarting lircd closes its socket, which can leave irexec disconnected or stopped.
	if wasIrexecActive {
		_ = exec.Command("systemctl", "restart", "irexec").Run()
	}
	return nil
}

func (b *RealBackend) RunCommand(cmdStr string) (string, error) {
	out, err := exec.Command("sh", "-c", cmdStr).CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func isSystemdActive(name string) bool {
	return exec.Command("systemctl", "is-active", "--quiet", name).Run() == nil
}

func rootChildEnv(base []string) []string {
	out := make([]string, 0, len(base)+3)
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "SUDO_USER", "SUDO_UID", "SUDO_GID", "USER", "LOGNAME", "HOME":
			continue
		}
		out = append(out, kv)
	}
	return append(out, "USER=root", "LOGNAME=root", "HOME=/root")
}

// finalizeDefaultIrrecordFile renames irrecord's default "irrecord.lircd.conf"
// to "<remote_name>.lircd.conf" after recording finishes, or removes it if empty.
func (b *RealBackend) finalizeDefaultIrrecordFile() {
	if b.cfg.LircdDir == "" {
		return
	}
	defPath := filepath.Join(b.cfg.LircdDir, "irrecord.lircd.conf")
	if _, err := os.Stat(defPath); err != nil {
		return
	}
	remotes, err := lircd.ParseFile(defPath)
	if err != nil || len(remotes) == 0 || strings.TrimSpace(remotes[0].Name) == "" {
		_ = os.Remove(defPath)
		return
	}
	target := filepath.Join(b.cfg.LircdDir, remotes[0].Name+".lircd.conf")
	if target != defPath {
		_ = os.Rename(defPath, target)
	}
}
