//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// osLocale – Windows display language (e.g. "pl-PL").
func osLocale() string {
	buf := make([]uint16, 85)
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
