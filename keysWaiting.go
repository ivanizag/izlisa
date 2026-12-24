package izlisa

/*
The queue of the keys of the Lisa OS, for who types faster than a person: once
it has 31 keys waiting the system beeps and drops the next ones.

It is in the data of the hardware interface, at $CC0000 (LIBHW DRIVERS). The
addresses are the ones of the Office System 3.1 and the Workshop 3.0. Another
system has something else there, and even the Lisa OS does at times, so the
table of what the keys type, before the queue, has to be in its place: some keys
type the same on every keyboard.
*/
const (
	hwKeyTable = 0xcc_02d2
	hwQueueIn  = 0xcc_0620
	hwQueueOut = 0xcc_0622
	hwQueue    = 32
)

var hwFixedKeys = map[uint32]uint8{0x45: 0x08, 0x46: 0x03, 0x48: 0x0d, 0x78: 0x09}

// KeysWaiting is how many keys the system has to read yet, if it is the Lisa
// OS and it can be told now
func (l *Lisa) KeysWaiting() (int, bool) {
	for key, code := range hwFixedKeys {
		if l.mm.Peek(hwKeyTable+key) != code {
			return 0, false
		}
	}
	word := func(address uint32) int {
		return int(l.mm.Peek(address))<<8 | int(l.mm.Peek(address+1))
	}
	in, out := word(hwQueueIn), word(hwQueueOut)
	if in >= hwQueue || out >= hwQueue {
		return 0, false
	}
	return (in - out + hwQueue) % hwQueue, true
}
