//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openWindow(url string) {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	exec.Command(name, url).Start()
}
