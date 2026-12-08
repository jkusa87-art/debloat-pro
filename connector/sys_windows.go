//go:build windows

package main

import (
	"os/exec"
	"syscall"
	"unsafe"
)

var kernel32 = syscall.NewLazyDLL("kernel32.dll")

func consoleSetup(title string) {
	// UTF-8 w konsoli (polskie znaki) i tytuł okna.
	kernel32.NewProc("SetConsoleOutputCP").Call(65001)
	if p, err := syscall.UTF16PtrFromString(title); err == nil {
		kernel32.NewProc("SetConsoleTitleW").Call(uintptr(unsafe.Pointer(p)))
	}
}

func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
