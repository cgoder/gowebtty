package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func main() {
	var (
		profileName = flag.String("profile", "", "profile to launch (default: the config's \"default\")")
		list        = flag.Bool("list", false, "list configured profiles and exit")
		stop        = flag.Bool("stop", false, "stop the background server for --profile and exit")
		stopAll     = flag.Bool("stop-all", false, "stop every background server and exit")
		showConfig  = flag.Bool("config", false, "print the config file path and exit")
		noWindow    = flag.Bool("no-window", false, "start or reuse the server without opening a window")
	)
	flag.Usage = usage
	flag.Parse()

	cfg, err := loadConfig()
	if err != nil {
		fatal(err)
	}

	if *showConfig {
		p, err := configPath()
		if err != nil {
			fatal(err)
		}
		fmt.Println(p)
		return
	}

	if *list {
		printProfiles(cfg)
		return
	}

	if *stopAll {
		stopAllServers()
		return
	}

	name := *profileName
	if name == "" {
		name = cfg.Default
	}
	if name == "" {
		fatal(fmt.Errorf("no profile given and no default configured"))
	}

	if *stop {
		st, err := loadState(name)
		if err != nil {
			fatal(err)
		}
		if st == nil {
			fmt.Printf("no running server for profile %q\n", name)
			return
		}
		if err := stopService(st); err != nil {
			fatal(err)
		}
		fmt.Printf("stopped profile %q (pid %d)\n", name, st.PID)
		return
	}

	profile, ok := cfg.Profiles[name]
	if !ok {
		fatal(fmt.Errorf("unknown profile %q; run with --list to see configured profiles", name))
	}
	profile = profile.withDefaults()

	// Positional arguments override the profile's command, so a shortcut can
	// do: gotty-desktop --profile shell -- htop
	if flag.NArg() > 0 {
		profile.Command = flag.Arg(0)
		profile.Args = flag.Args()[1:]
	}

	st := ensureServer(cfg, name, profile)

	fmt.Printf("local:   %s\n", st.URL)
	if profile.LAN {
		if ip := lanIP(); ip != "" {
			fmt.Printf("mobile:  http://%s:%d%s\n", ip, st.Port, st.Path)
		} else {
			fmt.Printf("mobile:  (no LAN IPv4 address found)\n")
		}
	}
	fmt.Printf("log:     %s\n", st.LogFile)

	if *noWindow {
		return
	}
	openWindow(profile.Title, st.URL, profile.Width, profile.Height)
}

// ensureServer reuses a live server for this profile, or starts a new one.
func ensureServer(cfg *Config, name string, profile Profile) *State {
	if st, err := loadState(name); err == nil && st != nil {
		if probe(st.URL) {
			return st
		}
		// Stale record: the process is gone or wedged. Clear it and restart.
		_ = clearState(name)
	}

	gottyBin, err := findGotty(cfg)
	if err != nil {
		fatal(err)
	}
	port, err := pickPort(profile.Port)
	if err != nil {
		fatal(err)
	}
	path, err := randomPath()
	if err != nil {
		fatal(err)
	}
	st, err := startService(gottyBin, name, profile, port, path)
	if err != nil {
		fatal(err)
	}
	return st
}

func printProfiles(cfg *Config) {
	names := make([]string, 0, len(cfg.Profiles))
	for n := range cfg.Profiles {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		p := cfg.Profiles[n]
		marker := " "
		if n == cfg.Default {
			marker = "*"
		}
		fmt.Printf("%s %-10s %s %v\n", marker, n, p.Command, p.Args)
	}
}

func stopAllServers() {
	dir, err := configDir()
	if err != nil {
		fatal(err)
	}
	matches, err := filepath.Glob(filepath.Join(dir, "state-*.json"))
	if err != nil {
		fatal(err)
	}
	if len(matches) == 0 {
		fmt.Println("no running servers")
		return
	}
	for _, m := range matches {
		base := filepath.Base(m)
		name := base[len("state-") : len(base)-len(".json")]
		st, err := loadState(name)
		if err != nil || st == nil {
			continue
		}
		if err := stopService(st); err != nil {
			fmt.Fprintf(os.Stderr, "failed to stop %q: %v\n", name, err)
			continue
		}
		fmt.Printf("stopped profile %q (pid %d)\n", name, st.PID)
	}
}

func usage() {
	out := flag.CommandLine.Output()
	fmt.Fprintf(out, `gotty-desktop — native window for a background GoTTY terminal.

Usage:
  gotty-desktop [flags] [-- command [args...]]

Flags:
`)
	flag.PrintDefaults()
	fmt.Fprintf(out, `
Examples:
  gotty-desktop                          # launch the default profile
  gotty-desktop --profile shell          # launch a named profile
  gotty-desktop --profile shell -- htop  # override the command
  gotty-desktop --profile shell --stop   # stop that profile's server
  gotty-desktop --stop-all               # stop every server
`)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "gotty-desktop:", err)
	os.Exit(1)
}
