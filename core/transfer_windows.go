package main

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

// IShellItem and IFileOperation live in the same single-threaded apartment.
// No command line, code-page conversion or interpolated script is involved.
var (
	transferOle      = syscall.NewLazyDLL("ole32.dll")
	transferShell    = syscall.NewLazyDLL("shell32.dll")
	clsFileOperation = syscall.GUID{Data1: 0x3ad05575, Data2: 0x8857, Data3: 0x4850, Data4: [8]byte{0x92, 0x77, 0x11, 0xb8, 0x5b, 0xdb, 0x8e, 0x09}}
	iidFileOperation = syscall.GUID{Data1: 0x947aab5f, Data2: 0x0a5c, Data3: 0x4c13, Data4: [8]byte{0xb4, 0xd6, 0x4b, 0xf7, 0x83, 0x6f, 0xc9, 0xf8}}
	iidShellItem     = syscall.GUID{Data1: 0x43826d1e, Data2: 0xe718, Data3: 0x42ee, Data4: [8]byte{0xbc, 0x55, 0xa1, 0xe2, 0x61, 0xc3, 0x7b, 0xfe}}
)

type transferCOM struct{ table *[23]uintptr }

func (o *transferCOM) invoke(slot int, args ...uintptr) error {
	hr, _, _ := syscall.SyscallN(o.table[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)...)
	return transferResult(hr)
}
func transferResult(hr uintptr) error {
	if uint32(hr) == 0x800704c7 || uint32(hr) == 0x80004004 {
		return context.Canceled
	}
	if int32(hr) < 0 {
		return fmt.Errorf("Windows IFileOperation: HRESULT 0x%08X", uint32(hr))
	}
	return nil
}
func transferItem(path string) (*transferCOM, error) {
	name, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	var item *transferCOM
	hr, _, _ := transferShell.NewProc("SHCreateItemFromParsingName").Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&iidShellItem)), uintptr(unsafe.Pointer(&item)))
	return item, transferResult(hr)
}

func nativeModelCopy(ctx context.Context, src, dst string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := transferOle.NewProc("CoInitializeEx").Call(0, 2)
	if err := transferResult(hr); err != nil {
		return err
	}
	defer transferOle.NewProc("CoUninitialize").Call()
	var op *transferCOM
	hr, _, _ = transferOle.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsFileOperation)), 0, 1, uintptr(unsafe.Pointer(&iidFileOperation)), uintptr(unsafe.Pointer(&op)))
	if err := transferResult(hr); err != nil {
		return err
	}
	defer op.invoke(2)
	file, err := transferItem(src)
	if err != nil {
		return err
	}
	defer file.invoke(2)
	dir, err := transferItem(filepath.Dir(dst))
	if err != nil {
		return err
	}
	defer dir.invoke(2)
	name, err := syscall.UTF16PtrFromString(filepath.Base(dst))
	if err != nil {
		return err
	}
	// FOF_NOERRORUI | FOFX_EARLYFAILURE. Keep the system progress and cancel UI.
	flags := uintptr(0x0400 | 0x00100000)
	if quietTransfer(ctx) {
		flags |= 0x0004
	}
	if err = op.invoke(5, flags); err != nil {
		return err
	}
	err = op.invoke(16, uintptr(unsafe.Pointer(file)), uintptr(unsafe.Pointer(dir)), uintptr(unsafe.Pointer(name)), 0)
	runtime.KeepAlive(name)
	if err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	perform := op.invoke(21)
	var aborted int32
	if err = op.invoke(22, uintptr(unsafe.Pointer(&aborted))); err != nil {
		return err
	}
	if perform != nil {
		return perform
	}
	if aborted != 0 {
		return context.Canceled
	}
	return ctx.Err()
}
