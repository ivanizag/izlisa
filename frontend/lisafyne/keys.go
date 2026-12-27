package main

import (
	"runtime"

	"fyne.io/fyne/v2"
)

/*
hostKey is a key of the keyboard of the computer as a key of the Lisa, by the
names of lisalayout. What counts is where a key is, not what it prints: the Lisa
does that. Fyne only names the keys by what they print, so they are told by the
code each system gives them.

They are the same keys as in lisaebiten: Alt and Super are the Apple key, and
Control is Option.
*/
type hostKey struct {
	name string

	// linux is that of evdev, to which X11 adds 8
	linux, windows, mac int
}

// alphaLock is a lock on the Lisa: it goes down on one press and up on the next
const alphaLock = "AlphaLock"

var hostKeys = []hostKey{
	{"`", 41, 0x29, 0x32},
	{"1", 2, 0x02, 0x12},
	{"2", 3, 0x03, 0x13},
	{"3", 4, 0x04, 0x14},
	{"4", 5, 0x05, 0x15},
	{"5", 6, 0x06, 0x17},
	{"6", 7, 0x07, 0x16},
	{"7", 8, 0x08, 0x1A},
	{"8", 9, 0x09, 0x1C},
	{"9", 10, 0x0A, 0x19},
	{"0", 11, 0x0B, 0x1D},
	{"-", 12, 0x0C, 0x1B},
	{"=", 13, 0x0D, 0x18},
	{"Backspace", 14, 0x0E, 0x33},

	{"Tab", 15, 0x0F, 0x30},
	{"Q", 16, 0x10, 0x0C},
	{"W", 17, 0x11, 0x0D},
	{"E", 18, 0x12, 0x0E},
	{"R", 19, 0x13, 0x0F},
	{"T", 20, 0x14, 0x11},
	{"Y", 21, 0x15, 0x10},
	{"U", 22, 0x16, 0x20},
	{"I", 23, 0x17, 0x22},
	{"O", 24, 0x18, 0x1F},
	{"P", 25, 0x19, 0x23},
	{"[", 26, 0x1A, 0x21},
	{"]", 27, 0x1B, 0x1E},
	{"Return", 28, 0x1C, 0x24},
	{"\\", 43, 0x2B, 0x2A},

	{alphaLock, 58, 0x3A, 0x39},
	{"A", 30, 0x1E, 0x00},
	{"S", 31, 0x1F, 0x01},
	{"D", 32, 0x20, 0x02},
	{"F", 33, 0x21, 0x03},
	{"G", 34, 0x22, 0x05},
	{"H", 35, 0x23, 0x04},
	{"J", 36, 0x24, 0x26},
	{"K", 37, 0x25, 0x28},
	{"L", 38, 0x26, 0x25},
	{";", 39, 0x27, 0x29},
	{"'", 40, 0x28, 0x27},

	{"Shift", 42, 0x2A, 0x38},
	{"Shift", 54, 0x36, 0x3C},
	{"<>", 86, 0x56, 0x0A},
	{"Z", 44, 0x2C, 0x06},
	{"X", 45, 0x2D, 0x07},
	{"C", 46, 0x2E, 0x08},
	{"V", 47, 0x2F, 0x09},
	{"B", 48, 0x30, 0x0B},
	{"N", 49, 0x31, 0x2D},
	{"M", 50, 0x32, 0x2E},
	{",", 51, 0x33, 0x2B},
	{".", 52, 0x34, 0x2F},
	{"/", 53, 0x35, 0x2C},

	{"Option", 29, 0x1D, 0x3B},
	{"Option", 97, 0x11D, 0x3E},
	{"Apple", 56, 0x38, 0x3A},
	{"Apple", 100, 0x138, 0x3D},
	{"Apple", 125, 0x15B, 0x37},
	{"Apple", 126, 0x15C, 0x36},
	{"Space", 57, 0x39, 0x31},

	{"Clear", 69, 0x145, 0x47},
	{"Pad/", 98, 0x135, 0x4B},
	{"Pad*", 55, 0x37, 0x43},
	{"Pad-", 74, 0x4A, 0x4E},
	{"Pad+", 78, 0x4E, 0x45},
	{"Pad7", 71, 0x47, 0x59},
	{"Pad8", 72, 0x48, 0x5B},
	{"Pad9", 73, 0x49, 0x5C},
	{"Pad4", 75, 0x4B, 0x56},
	{"Pad5", 76, 0x4C, 0x57},
	{"Pad6", 77, 0x4D, 0x58},
	{"Pad1", 79, 0x4F, 0x53},
	{"Pad2", 80, 0x50, 0x54},
	{"Pad3", 81, 0x51, 0x55},
	{"Pad0", 82, 0x52, 0x52},
	{"Pad.", 83, 0x53, 0x41},
	{"PadEnter", 96, 0x11C, 0x4C},
}

// noKey is for the systems without a key
const noKey = -1

// pauseKey has no name in Fyne
var pauseKey = hostKey{"Pause", 119, 0x45, noKey}

// x11Offset is what X11 adds to the codes of evdev
const x11Offset = 8

func (k hostKey) code(system string) int {
	switch system {
	case "windows":
		return k.windows
	case "darwin":
		return k.mac
	default:
		return k.linux + x11Offset
	}
}

var keysByCode = keysFor(runtime.GOOS)

func keysFor(system string) map[int]string {
	keys := map[int]string{}
	for _, key := range append([]hostKey{pauseKey}, hostKeys...) {
		if code := key.code(system); code != noKey {
			keys[code] = key.name
		}
	}
	return keys
}

// keyOf is the key of the Lisa for an event, or nothing
func keyOf(event *fyne.KeyEvent) string {
	return keysByCode[event.Physical.ScanCode]
}
