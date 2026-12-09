package utils

import (
	"net"
	"net/url"
	"os/exec"
	"runtime"
)

// OpenInBrowser asks the operating system to open url in the user's default
// browser. It only uses the standard library: no cgo, no bundled webview.
func OpenInBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}

// LocalURL picks the first URL that is reachable from this machine, replacing
// wildcard binds (0.0.0.0, ::) with the loopback address. Returns "" when
// there is nothing usable.
func LocalURL(urls []string) string {
	for _, raw := range urls {
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		host := u.Hostname()
		if host == "0.0.0.0" || host == "::" || host == "" {
			u.Host = net.JoinHostPort("127.0.0.1", u.Port())
		}
		return u.String()
	}
	return ""
}
