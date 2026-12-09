package main

import (
	"crypto/rand"
	"encoding/json"
	"os"
	"path/filepath"
)

// Config is what the tray persists between launches. It lives in
// ~/Library/Application Support/GoWebTTY/config.json so that a random path
// survives restarts and the shortcut keeps working.
type Config struct {
	Port        int      `json:"port"`
	Path        string   `json:"path"`
	Command     string   `json:"command"`
	Args        []string `json:"args"`
	Dir         string   `json:"dir,omitempty"`
	PermitWrite bool     `json:"permitWrite"`
	OpenOnStart bool     `json:"openOnStart"`
}

func configPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	next := filepath.Join(dir, "GoWebTTY", "config.json")
	if _, err := os.Stat(next); err == nil {
		return next, nil
	}
	// Keep reading a config written by the earlier GoTTY name.
	legacy := filepath.Join(dir, "GoTTY", "config.json")
	if _, err := os.Stat(legacy); err == nil {
		return legacy, nil
	}
	return next, nil
}

// LoadConfig reads the persisted config, creating a default one on first run.
func LoadConfig() (*Config, error) {
	p, err := configPath()
	if err != nil {
		return nil, err
	}
	if data, err := os.ReadFile(p); err == nil {
		var c Config
		if err := json.Unmarshal(data, &c); err != nil {
			return nil, err
		}
		// Configs written before the Dir field existed get it filled in, so the
		// starting directory is visible and editable rather than implicit.
		if c.Dir == "" {
			c.Dir = homeDir()
			if out, err := json.MarshalIndent(&c, "", "  "); err == nil {
				os.WriteFile(p, out, 0o644)
			}
		}
		return &c, nil
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	c := defaultConfig()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		return nil, err
	}
	return c, nil
}

func defaultConfig() *Config {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/zsh"
	}
	return &Config{
		Port:        8080,
		Path:        "/" + randToken(8) + "/",
		Command:     shell,
		Args:        []string{"-l"},
		Dir:         homeDir(),
		PermitWrite: true,
		OpenOnStart: true,
	}
}

// homeDir is where the shell starts. A launcher opened from Finder inherits
// cwd "/", so without this the terminal would land at the filesystem root.
func homeDir() string {
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		return h
	}
	return os.Getenv("HOME")
}

func randToken(n int) string {
	const alphabet = "abcdefghijkmnpqrstuvwxyz23456789"
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		for i := range b {
			b[i] = alphabet[i%len(alphabet)]
		}
	}
	for i := range b {
		b[i] = alphabet[int(b[i])%len(alphabet)]
	}
	return string(b)
}
