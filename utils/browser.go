package utils

import (
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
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

// ExistingURL builds the URL a server with these options would listen on,
// for probing whether an instance is already running. It takes the first
// address when several are configured and rewrites wildcards to loopback.
// Returns "" when the options cannot describe a predictable URL.
func ExistingURL(address, port, path string) string {
	if port == "" || port == "0" {
		return ""
	}
	host := strings.TrimSpace(strings.Split(address, ",")[0])
	if host == "0.0.0.0" || host == "::" || host == "" {
		host = "127.0.0.1"
	}
	if path == "" {
		path = "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	if !strings.HasSuffix(path, "/") {
		path += "/"
	}
	return "http://" + net.JoinHostPort(host, port) + path
}

// ProbeURL reports whether something answers HTTP at rawurl. GoTTY only
// allocates a PTY when a WebSocket connects, so a plain GET has no side
// effects on the running session.
func ProbeURL(rawurl string) bool {
	client := &http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(rawurl)
	if err != nil {
		return false
	}
	resp.Body.Close()
	return true
}
