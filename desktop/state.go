package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"
)

const appDirName = "gotty-desktop"

// State is the on-disk record of a running background gotty process. The
// desktop shell reads it to decide whether to reuse an existing server or
// spawn a fresh one.
type State struct {
	PID       int    `json:"pid"`
	Port      int    `json:"port"`
	Path      string `json:"path"`
	Profile   string `json:"profile"`
	Command   string `json:"command"`
	URL       string `json:"url"`
	LogFile   string `json:"log_file"`
	StartedAt string `json:"started_at"`
}

func configDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, appDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

func logDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(home, "Library", "Logs", appDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

// statePath is per-profile: each profile owns its own port, path and process,
// so several terminals can run side by side.
func statePath(profile string) (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "state-"+profile+".json"), nil
}

func loadState(profile string) (*State, error) {
	p, err := statePath(profile)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, err
	}
	return &st, nil
}

func saveState(st *State) error {
	p, err := statePath(st.Profile)
	if err != nil {
		return err
	}
	st.StartedAt = time.Now().Format(time.RFC3339)
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}

func clearState(profile string) error {
	p, err := statePath(profile)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
