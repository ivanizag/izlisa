package izlisa

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParameterMemoryIsKept(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "pram.bin")

	l := testLisa(t)
	if err := l.floppy.loadPram(filename); err != nil {
		t.Fatal(err)
	}
	// ROM H's addresses: the system's area starts at $FCC181
	l.mm.accessIO(ioFloppyBase+0x181, true, 0x42)
	l.mm.accessIO(ioFloppyBase+0x1ff, true, 0x99)
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(filename); err != nil || len(data) != pramSize {
		t.Fatalf("the file is %v bytes, %v", len(data), err)
	}

	again := testLisa(t)
	if err := again.floppy.loadPram(filename); err != nil {
		t.Fatal(err)
	}
	again.reset()
	if got := again.mm.accessIO(ioFloppyBase+0x181, false, 0); got != 0x42 {
		t.Errorf("$FCC181 is $%02x after a restart", got)
	}
	if got := again.mm.accessIO(ioFloppyBase+0x1ff, false, 0); got != 0x99 {
		t.Errorf("$FCC1FF is $%02x after a restart", got)
	}
}

func TestParameterMemoryUnchangedIsNotWritten(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "pram.bin")
	l := testLisa(t)
	if err := l.floppy.loadPram(filename); err != nil {
		t.Fatal(err)
	}
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filename); !os.IsNotExist(err) {
		t.Error("a blank, unchanged parameter memory was written")
	}
}

// The ROM's VFYCHKSM over the words of the system's area, $FCC181 on:
// added, rotated left, and 0 at the end if valid
func pramChecksumValid(shared []uint8) bool {
	sum := uint16(0)
	for i := 0xc0; i < pramEnd; i += 2 {
		sum += uint16(shared[i])<<8 | uint16(shared[i+1])
		sum = sum<<1 | sum>>15
	}
	return sum == 0
}

func TestBlankParameterMemoryIsInvalid(t *testing.T) {
	l := testLisa(t)
	if err := l.floppy.loadPram(""); err != nil {
		t.Fatal(err)
	}
	if pramChecksumValid(l.floppy.shared[:]) {
		t.Error("the ROM takes a blank parameter memory as valid")
	}
	var zeros [floppySharedSize]uint8
	if !pramChecksumValid(zeros[:]) {
		t.Error("the checksum is not the ROM's: zeros pass it")
	}
}
