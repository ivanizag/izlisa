package izlisa

/*
Where the pointer is on the screen, for a frontend that has to take it to a
place: a finger on a touch screen points, while the mouse of the Lisa can only
be pushed.

The Lisa doesn't tell the hardware, but every system that has a pointer keeps
it in memory, two words, and each is known by something else it has there:

  - The Lisa OS and its Workshop, with the hardware interface (LIBHW DRIVERS)
    and its data at $CC0000: MousX and MousY, known by the table of keys as in
    keysWaiting.go.
  - LisaTest, with the same hardware interface in its version for the Monitor,
    whose data are at $F00, a few bytes shorter.
  - MacWorks, with the low memory of a Macintosh: RawMouse, at $82C, the line
    first. CrsrPin, the rectangle the pointer is kept in, is the whole screen.
  - The boot ROM, H and 3A alike, while the processor is in it.

Xenix and CP/M have no pointer, and there is none to tell of either while a
system starts.
*/
const (
	hwPointer = 0xcc_00f0

	monitorKeyTable = 0x11ce
	monitorPointer  = 0x0fec

	macRawMouse = 0x82c
	macCrsrPin  = 0x834

	romPointer = 0x486
)

// Pointer is where the pointer is, in pixels of the screen, if there is one
// and it can be told now
func (l *Lisa) Pointer() (x int, y int, ok bool) {
	pc := l.cpu.GetPC()
	switch {
	case l.hasKeyTable(hwKeyTable):
		x, y = l.peekWord(hwPointer), l.peekWord(hwPointer+2)
	case l.hasKeyTable(monitorKeyTable):
		x, y = l.peekWord(monitorPointer), l.peekWord(monitorPointer+2)
	case l.hasMacPointer():
		x, y = l.peekWord(macRawMouse+2), l.peekWord(macRawMouse)
	case pc >= romAddress && pc < romAddress+romSize:
		x, y = l.peekWord(romPointer), l.peekWord(romPointer+2)
	default:
		return 0, 0, false
	}
	width, height := l.ScreenSize()
	return x, y, x < width && y < height
}

// hasKeyTable tells if the table of what the keys type of the hardware
// interface is at an address: some keys type the same on every keyboard
func (l *Lisa) hasKeyTable(address uint32) bool {
	for key, code := range hwFixedKeys {
		if l.mm.Peek(address+key) != code {
			return false
		}
	}
	return true
}

func (l *Lisa) hasMacPointer() bool {
	width, height := l.ScreenSize()
	return l.SquarePixels() && l.peekWord(macCrsrPin) == 0 && l.peekWord(macCrsrPin+2) == 0 &&
		l.peekWord(macCrsrPin+4) == height && l.peekWord(macCrsrPin+6) == width
}

func (l *Lisa) peekWord(address uint32) int {
	return int(l.mm.Peek(address))<<8 | int(l.mm.Peek(address+1))
}
