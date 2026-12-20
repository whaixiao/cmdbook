package main

import (
	"errors"
	"os/exec"
	"runtime"
	"strings"
)

func copyToClipboard(s string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		// shortcut: clip.exe reads the OEM codepage, so non-ASCII text may garble; switch to Set-Clipboard if that bites.
		c = exec.Command("clip")
	case "darwin":
		c = exec.Command("pbcopy")
	default:
		for _, args := range [][]string{{"wl-copy"}, {"xclip", "-selection", "clipboard"}, {"xsel", "--clipboard", "--input"}} {
			if _, err := exec.LookPath(args[0]); err == nil {
				c = exec.Command(args[0], args[1:]...)
				break
			}
		}
		if c == nil {
			return errors.New("no se encontró wl-copy, xclip ni xsel")
		}
	}
	c.Stdin = strings.NewReader(s)
	return c.Run()
}
