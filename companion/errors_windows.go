package main

import (
	"syscall"
	"unsafe"
)

func reportStartup(err error) {
	msg, _ := syscall.UTF16PtrFromString("Could not start AWACS:\n" + err.Error())
	title, _ := syscall.UTF16PtrFromString("Nuclear Option AWACS")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
}
