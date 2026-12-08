//go:build !windows

package main

func startsWithWindows() bool { return false }

func startWithWindows(on bool) error { return errNoCamera }
