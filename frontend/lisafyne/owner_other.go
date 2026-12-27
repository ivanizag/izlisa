//go:build !windows

package main

import "fyne.io/fyne/v2/driver"

// ownerOf is a window as zenity takes the one that a dialog belongs to, or nil
func ownerOf(context any) any {
	if is, ok := context.(driver.X11WindowContext); ok {
		return int(is.WindowHandle)
	}
	return nil
}
