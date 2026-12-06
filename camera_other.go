//go:build !windows

package main

import "errors"

var errNoCamera = errors.New("The virtual camera only works on Windows.")

type camera struct{}

func camSupported() bool { return false }

func placeCamDLL(string) error { return nil }

func camInstalled(string) bool { return false }

func openCamera(string) (*camera, error) { return nil, errNoCamera }

func (c *camera) Send([]byte) {}

func (c *camera) InUse() bool { return false }

func (c *camera) Close() {}

func installCamera(string, bool) error { return errNoCamera }

func runRegister(string, bool) int { return 1 }

func declined(error) bool { return false }
