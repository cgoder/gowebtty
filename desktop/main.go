package main

// A launcher, not a shell. It owns two things: the gotty child process and a
// menu bar icon. The terminal lives in whatever browser the user opens; the
// app never creates a window, so closing the browser leaves the server up and
// any browser pointed at the URL picks the session back up.

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gogpu/systray"
)

func main() {
	// The macOS status item must be created on the main thread.
	runtime.LockOSThread()

	cfg, err := LoadConfig()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	svc := NewService(cfg)
	if err := svc.Start(); err != nil {
		log.Printf("start server: %v", err)
	}

	if cfg.OpenOnStart {
		go func() {
			if err := svc.WaitReady(15 * time.Second); err != nil {
				log.Printf("wait ready: %v", err)
				return
			}
			OpenURL(svc.URL())
		}()
	}

	var tray *systray.SystemTray
	quit := func() {
		svc.Stop()
		if tray != nil {
			tray.Remove()
		}
		os.Exit(0)
	}

	menu := systray.NewMenu()
	menu.Add("Open in Browser", func() { OpenURL(svc.URL()) })
	menu.Add("Copy URL", func() { CopyToClipboard(svc.URL()) })
	menu.AddSeparator()
	menu.Add("Restart Server", func() {
		if err := svc.Restart(); err != nil {
			log.Printf("restart: %v", err)
			return
		}
		if err := svc.WaitReady(15 * time.Second); err == nil {
			OpenURL(svc.URL())
		}
	})
	menu.AddSeparator()
	menu.Add("Quit", quit)

	tray = systray.New()
	tray.SetTemplateIcon(trayIcon()).
		SetTooltip(fmt.Sprintf("GoWebTTY — %s", svc.URL())).
		SetMenu(menu).
		Show()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sig
		quit()
	}()

	if err := tray.Run(); err != nil {
		log.Printf("tray: %v", err)
	}
	svc.Stop()
}
