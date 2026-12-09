package main

import (
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

// Service owns the gotty child process. Running it as a child keeps the
// tray binary tiny and means a tray crash cannot take the terminal down.
type Service struct {
	cfg *Config
	cmd *exec.Cmd
}

func NewService(cfg *Config) *Service { return &Service{cfg: cfg} }

func (s *Service) URL() string {
	return fmt.Sprintf("http://localhost:%d%s", s.cfg.Port, s.cfg.Path)
}

// workDir is the shell's starting directory. Older config files predate the
// Dir field, so an empty value falls back to home rather than to the cwd the
// launcher happened to inherit.
func (s *Service) workDir() string {
	if s.cfg.Dir != "" {
		return s.cfg.Dir
	}
	return homeDir()
}

func (s *Service) Start() error {
	bin, err := gottyBinary()
	if err != nil {
		return err
	}
	args := []string{
		"--port", strconv.Itoa(s.cfg.Port),
		"--path", s.cfg.Path,
	}
	if s.cfg.PermitWrite {
		args = append(args, "--permit-write")
	}
	args = append(args, s.cfg.Command)
	args = append(args, s.cfg.Args...)

	cmd := exec.Command(bin, args...)
	cmd.Dir = s.workDir()
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	s.cmd = cmd
	return nil
}

func (s *Service) Stop() {
	if s.cmd == nil || s.cmd.Process == nil {
		return
	}
	s.cmd.Process.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() {
		s.cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		s.cmd.Process.Kill()
	}
	s.cmd = nil
}

func (s *Service) Restart() error {
	s.Stop()
	return s.Start()
}

// WaitReady polls the URL until the server answers or the deadline passes.
func (s *Service) WaitReady(d time.Duration) error {
	deadline := time.Now().Add(d)
	client := &http.Client{Timeout: time.Second}
	for time.Now().Before(deadline) {
		resp, err := client.Get(s.URL())
		if err == nil {
			resp.Body.Close()
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("server not ready after %s", d)
}

// gottyBinary looks for the server binary in the app bundle first, then next
// to the tray binary, then on PATH. The first two cover "double-click the
// .app" and "go run ./desktop" respectively.
func gottyBinary() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(exe)
	for _, c := range []string{
		filepath.Join(dir, "..", "Resources", "gotty"),
		filepath.Join(dir, "gotty"),
	} {
		if st, err := os.Stat(c); err == nil && !st.IsDir() {
			return filepath.Abs(c)
		}
	}
	if p, err := exec.LookPath("gotty"); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("gotty binary not found (looked in %s and PATH)", dir)
}
