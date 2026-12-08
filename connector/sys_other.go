//go:build !windows

package main

import "os/exec"

func consoleSetup(title string) {}

func hideWindow(c *exec.Cmd) {}
