package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	// readyTimeout bounds how long we wait for a freshly spawned gotty to
	// answer HTTP. A cold start is well under a second; this is slack for a
	// loaded machine.
	readyTimeout = 15 * time.Second

	// stopGrace is how long we give gotty to exit after SIGTERM before
	// escalating to SIGKILL.
	stopGrace = 3 * time.Second
)

// findGotty resolves the gotty binary. An explicit path in the config wins,
// then a sibling of this executable, then $PATH.
func findGotty(cfg *Config) (string, error) {
	if cfg.Gotty != "" {
		p := expandHome(cfg.Gotty)
		if _, err := os.Stat(p); err != nil {
			return "", fmt.Errorf("configured gotty binary %q is not usable: %w", p, err)
		}
		return p, nil
	}

	if self, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(self), "gotty")
		if fi, err := os.Stat(candidate); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return candidate, nil
		}
	}

	if p, err := exec.LookPath("gotty"); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("gotty binary not found: put it next to this executable, add it to $PATH, or set %q in the config", "gotty")
}

// probe reports whether a gotty instance answers at url with HTTP 200.
func probe(url string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode == http.StatusOK
}

// pickPort returns the first bindable port at or after preferred. The tiny
// window between this check and gotty's own bind is acceptable for a
// single-user loopback service.
func pickPort(preferred int) (int, error) {
	for port := preferred; port < preferred+50; port++ {
		l, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
		if err == nil {
			_ = l.Close()
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free port in range %d-%d", preferred, preferred+49)
}

// randomPath returns a URL path that acts as a bearer secret: knowing it is
// the only way to reach the terminal.
func randomPath() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "/" + hex.EncodeToString(b) + "/", nil
}

// lanIP returns the first non-loopback IPv4 address, or "" when the machine is
// offline.
func lanIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return ""
	}
	for _, a := range addrs {
		ipnet, ok := a.(*net.IPNet)
		if !ok || ipnet.IP.IsLoopback() || ipnet.IP.To4() == nil {
			continue
		}
		if ipnet.IP.IsLinkLocalUnicast() {
			continue
		}
		return ipnet.IP.String()
	}
	return ""
}

// startService spawns gotty in its own session so it survives this process
// exiting, then waits until it answers HTTP.
func startService(gottyBin string, profileName string, p Profile, port int, path string) (*State, error) {
	addr := "127.0.0.1"
	if p.LAN {
		addr = "0.0.0.0"
	}

	args := []string{
		"--address", addr,
		"--port", strconv.Itoa(port),
		"--path", path,
		"--width", strconv.Itoa(p.Width),
		"--height", strconv.Itoa(p.Height),
	}
	if p.permitWrite() {
		args = append(args, "--permit-write")
	}
	if p.reconnect() {
		args = append(args, "--reconnect")
	}
	// Terminate flag parsing so a command like "bash -l" is not mistaken for
	// gotty's own options.
	args = append(args, "--", p.Command)
	args = append(args, p.Args...)

	ldir, err := logDir()
	if err != nil {
		return nil, err
	}
	logFile := filepath.Join(ldir, profileName+".log")
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}

	cmd := exec.Command(gottyBin, args...)
	cmd.Dir = expandHome(p.Dir)
	cmd.Stdout = f
	cmd.Stderr = f
	cmd.Stdin = nil
	cmd.Env = os.Environ()
	// Setsid detaches the child from our session: closing the window (and thus
	// this process) does not take the terminal server down with it.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := cmd.Start(); err != nil {
		f.Close()
		return nil, fmt.Errorf("failed to start gotty: %w", err)
	}
	_ = f.Close()

	loopback := fmt.Sprintf("http://127.0.0.1:%d%s", port, path)
	st := &State{
		PID:     cmd.Process.Pid,
		Port:    port,
		Path:    path,
		Profile: profileName,
		Command: strings.Join(append([]string{p.Command}, p.Args...), " "),
		URL:     loopback,
		LogFile: logFile,
	}
	if err := saveState(st); err != nil {
		return nil, err
	}

	deadline := time.Now().Add(readyTimeout)
	for time.Now().Before(deadline) {
		if probe(loopback) {
			return st, nil
		}
		if !processAlive(st.PID) {
			return nil, fmt.Errorf("gotty exited during startup, see %s", logFile)
		}
		time.Sleep(120 * time.Millisecond)
	}
	return nil, fmt.Errorf("gotty did not become ready within %s, see %s", readyTimeout, logFile)
}

// stopService terminates the whole process group started by startService.
func stopService(st *State) error {
	if st == nil {
		return nil
	}
	if st.PID > 0 && processAlive(st.PID) {
		// Negative pid targets the group created by Setsid.
		_ = syscall.Kill(-st.PID, syscall.SIGTERM)

		deadline := time.Now().Add(stopGrace)
		for time.Now().Before(deadline) && processAlive(st.PID) {
			time.Sleep(100 * time.Millisecond)
		}
		if processAlive(st.PID) {
			_ = syscall.Kill(-st.PID, syscall.SIGKILL)
		}
	}
	return clearState(st.Profile)
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || err == syscall.EPERM
}

func expandHome(p string) string {
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return p
		}
		return filepath.Join(home, strings.TrimPrefix(p, "~"))
	}
	return p
}
