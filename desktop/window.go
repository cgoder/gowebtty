package main

import (
	webview "github.com/webview/webview_go"
)

// openWindow shows url in a native WKWebView window and blocks until the
// window is closed. The terminal server runs in a separate, detached process,
// so closing the window never kills it.
func openWindow(title, url string, width, height int) {
	// Keep the window inside the usable screen area: the configured default
	// can be wider than a laptop display.
	if sw, sh := screenSize(); sw > 0 && sh > 0 {
		if width > sw*9/10 {
			width = sw * 9 / 10
		}
		if height > sh*9/10 {
			height = sh * 9 / 10
		}
	}

	w := webview.New(false)
	defer w.Destroy()

	w.SetTitle(title)
	w.SetSize(width, height, webview.HintNone)
	w.Navigate(url)

	// Center and raise the window once the native window exists.
	w.Dispatch(func() {
		activateWindow(w.Window())
	})

	w.Run()
}
