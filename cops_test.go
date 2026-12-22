package izlisa

import "testing"

const testIfrCA1 = 1 << 1

// copsRun lets the time pass, a line at a time, for the COPS to hand bytes
func copsRun(l *Lisa, cycles uint64) {
	for end := l.cycles + cycles; l.cycles < end; {
		l.cycles += cyclesPerLine
		l.cops.tick()
	}
}

// copsHas checks the byte on the port, with the CA1 flag of a byte unread
func copsHas(t *testing.T, l *Lisa, want uint8) {
	t.Helper()
	if l.via1.Read(13)&testIfrCA1 == 0 {
		t.Fatalf("no byte on the port, want $%02x", want)
	}
	if got := l.via1.Read(1); got != want {
		t.Fatalf("$%02x on the port, want $%02x", got, want)
	}
}

// A key pressed while the boot ROM tests the machine waits for it to look:
// the startup menu
func TestCopsKeepsAKeyUntilRead(t *testing.T) {
	l := testLisa(t)
	l.cops.keyEvent(0x70, true)
	l.cops.keyEvent(0x70, false)
	copsRun(l, CPUClockHz/2)
	copsHas(t, l, 0xf0)
	copsRun(l, copsByteGap+cyclesPerLine)
	copsHas(t, l, 0x70)
}

// A reset forgets the key left unread, and the reset report waits to be read:
// the boot ROM's keyboard test reads it 1.6 seconds after the reset
func TestCopsResetForgetsWhatWasNotRead(t *testing.T) {
	l := testLisa(t)
	l.cops.keyEvent(0x71, false)
	copsRun(l, copsByteGap+cyclesPerLine)

	l.cops.viaWrite(2, 0x01) // DDRB: the reset line out, low
	l.cops.viaWrite(0, 0x00)
	l.cops.viaWrite(0, 0x01)
	copsRun(l, copsByteGap+cyclesPerLine)
	if got := l.via1.Read(15); got != copsReset {
		t.Fatalf("$%02x on the port after the reset, want $%02x", got, copsReset)
	}
	copsRun(l, CPUClockHz*2)
	copsHas(t, l, copsReset)
	copsRun(l, copsByteGap+cyclesPerLine)
	copsHas(t, l, keyboardIdUS)
}
