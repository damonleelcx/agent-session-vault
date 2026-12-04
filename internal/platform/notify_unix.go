//go:build !windows

package platform

import "os/exec"

func osNotify(title, body string) error {
	return exec.Command("notify-send", title, body).Run()
}
