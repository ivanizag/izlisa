package main

import (
	"fyne.io/fyne/v2/driver"
	"golang.org/x/sys/windows"
)

// ownerOf is a window as zenity takes the one that a dialog belongs to, or nil
func ownerOf(context any) any {
	if is, ok := context.(driver.WindowsWindowContext); ok {
		return windows.HWND(is.HWND)
	}
	return nil
}
