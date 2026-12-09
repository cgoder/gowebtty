package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Profile describes one launchable terminal. A profile is the unit a
// "pre-made shortcut" points at.
type Profile struct {
	Command     string   `json:"command"`
	Args        []string `json:"args,omitempty"`
	Dir         string   `json:"dir,omitempty"`
	PermitWrite *bool    `json:"permit_write,omitempty"`
	Reconnect   *bool    `json:"reconnect,omitempty"`
	LAN         bool     `json:"lan,omitempty"`
	Port        int      `json:"port,omitempty"`
	Title       string   `json:"title,omitempty"`
	Width       int      `json:"width,omitempty"`
	Height      int      `json:"height,omitempty"`
}

// Config is the whole desktop-shell configuration file.
type Config struct {
	// Gotty is an explicit path to the gotty binary. Empty means "look next to
	// this executable, then $PATH".
	Gotty    string             `json:"gotty,omitempty"`
	Default  string             `json:"default"`
	Profiles map[string]Profile `json:"profiles"`
}

func boolPtr(v bool) *bool { return &v }

func defaultConfig() *Config {
	return &Config{
		Default: "pi",
		Profiles: map[string]Profile{
			"pi": {
				Command:     "pi",
				Dir:         "~",
				PermitWrite: boolPtr(true),
				Reconnect:   boolPtr(true),
				Port:        18080,
				Title:       "PI",
				Width:       1280,
				Height:      820,
			},
			"shell": {
				Command:     "bash",
				Args:        []string{"-l"},
				Dir:         "~",
				PermitWrite: boolPtr(true),
				Reconnect:   boolPtr(true),
				Port:        18081,
				Title:       "Shell",
				Width:       1280,
				Height:      820,
			},
		},
	}
}

func configPath() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// loadConfig reads the config file, writing the default one on first run.
func loadConfig() (*Config, error) {
	p, err := configPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		cfg := defaultConfig()
		if err := writeConfig(p, cfg); err != nil {
			return nil, err
		}
		return cfg, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}
	return &cfg, nil
}

func writeConfig(path string, cfg *Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

// defaults fills unset numeric/string fields so callers never see zeros.
func (p Profile) withDefaults() Profile {
	if p.Port == 0 {
		p.Port = 18080
	}
	if p.Width == 0 {
		p.Width = 1280
	}
	if p.Height == 0 {
		p.Height = 820
	}
	if p.Title == "" {
		p.Title = p.Command
	}
	if p.Dir == "" {
		p.Dir = "~"
	}
	return p
}

func (p Profile) permitWrite() bool {
	return p.PermitWrite == nil || *p.PermitWrite
}

func (p Profile) reconnect() bool {
	return p.Reconnect == nil || *p.Reconnect
}
