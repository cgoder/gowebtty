package main

import "os/exec"

// OpenURL hands the URL to the default browser.
func OpenURL(u string) {
	exec.Command("open", u).Start()
}

// CopyToClipboard pipes the string through pbcopy.
func CopyToClipboard(s string) {
	cmd := exec.Command("pbcopy")
	in, err := cmd.StdinPipe()
	if err != nil {
		return
	}
	if err := cmd.Start(); err != nil {
		return
	}
	in.Write([]byte(s))
	in.Close()
	cmd.Wait()
}
