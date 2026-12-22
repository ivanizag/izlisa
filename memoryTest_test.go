package izlisa

import "testing"

// The memory test is found by its bytes wherever it is in the ROM, and the
// processor is in it only between its first and last byte
func TestTestingMemory(t *testing.T) {
	rom := make([]uint8, romSize)
	copy(rom[0x0d5e:], romMemoryTest)
	l := newLisa(NewConfiguration(), rom)
	for _, c := range []struct {
		pc   uint32
		want bool
	}{
		{0xfe0d5c, false},
		{0xfe0d5e, true},
		{0xfe0d5e + uint32(len(romMemoryTest)) - 2, true},
		{0xfe0d5e + uint32(len(romMemoryTest)), false},
	} {
		l.cpu.SetPC(c.pc)
		if got := l.TestingMemory(); got != c.want {
			t.Errorf("at $%06x testing memory %v, want %v", c.pc, got, c.want)
		}
	}
}

// A ROM without the memory test is never in it
func TestTestingMemoryNotThere(t *testing.T) {
	l := newLisa(NewConfiguration(), make([]uint8, romSize))
	l.cpu.SetPC(romAddress)
	if l.TestingMemory() {
		t.Error("testing memory in a ROM of zeros")
	}
}
