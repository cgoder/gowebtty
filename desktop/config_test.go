package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestConfigPathUsesCurrentAppName(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))

	base, err := os.UserConfigDir()
	if err != nil {
		t.Fatalf("UserConfigDir: %v", err)
	}
	next := filepath.Join(base, "GoWebTTY", "config.json")
	legacy := filepath.Join(base, "GoTTY", "config.json")

	got, err := configPath()
	if err != nil {
		t.Fatalf("configPath: %v", err)
	}
	if got != next {
		t.Fatalf("fresh install: got %s, want %s", got, next)
	}

	if err := os.MkdirAll(filepath.Dir(legacy), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = configPath()
	if err != nil {
		t.Fatalf("configPath: %v", err)
	}
	if got != legacy {
		t.Fatalf("legacy config: got %s, want %s", got, legacy)
	}

	if err := os.MkdirAll(filepath.Dir(next), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(next, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err = configPath()
	if err != nil {
		t.Fatalf("configPath: %v", err)
	}
	if got != next {
		t.Fatalf("new config: got %s, want %s", got, next)
	}
}
