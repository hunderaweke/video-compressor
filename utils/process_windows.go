//go:build windows

package utils

import "syscall"

func newCommandSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		HideWindow: true,
	}
}