package izlisa

import (
	"os"
	"path/filepath"
	"testing"
)

func blankDiskette(sides int) *diskette {
	image := newBlockImage(800*sides, disketteTagSize)
	image.name = "test"
	d, err := newDiskette(image)
	if err != nil {
		panic(err)
	}
	return d
}

func TestSonyBlocks(t *testing.T) {
	d := blankDiskette(1)
	cases := []struct{ track, side, sector, block int }{
		{0, 0, 0, 0},
		{0, 0, 11, 11},
		{1, 0, 0, 12},
		{16, 0, 0, 16 * 12},
		{79, 0, 7, 799},
		{0, 0, 12, -1}, // only 12 sectors on the outer tracks
		{79, 0, 8, -1},
		{0, 1, 0, -1}, // one side
	}
	for _, c := range cases {
		if got := d.blockOf(c.track, c.side, c.sector); got != c.block {
			t.Errorf("track %v side %v sector %v is block %v, want %v",
				c.track, c.side, c.sector, got, c.block)
		}
	}

	d2 := blankDiskette(2)
	if got := d2.blockOf(0, 1, 0); got != 12 {
		t.Errorf("the second side of track 0 starts at %v", got)
	}
	if got := d2.blockOf(79, 1, 7); got != 1599 {
		t.Errorf("the last sector of an 800K diskette is %v", got)
	}
}

func TestDC42RoundTrip(t *testing.T) {
	d := blankDiskette(1)
	d.data[5] = 0x42
	d.tags[13] = 0x99
	raw := d.buildDC42()

	e := &blockImage{tagSize: disketteTagSize}
	if err := e.parse(raw); err != nil {
		t.Fatal(err)
	}
	if e.name != "test" || e.data[5] != 0x42 || e.tags[13] != 0x99 || e.blocks != 800 {
		t.Error("the image did not come back the same")
	}
}

func TestDisketteWritesBack(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "disk.dc42")
	if err := os.WriteFile(filename, blankDiskette(1).buildDC42(), 0644); err != nil {
		t.Fatal(err)
	}
	d, err := loadDiskette(filename)
	if err != nil {
		t.Fatal(err)
	}
	tag := make([]uint8, disketteTagSize)
	data := make([]uint8, blockSize)
	tag[0], data[0] = 0xaa, 0x55
	d.write(3, tag, data)
	if err := d.flush(); err != nil {
		t.Fatal(err)
	}

	e, err := loadDiskette(filename)
	if err != nil {
		t.Fatal(err)
	}
	e.read(3, tag, data)
	if tag[0] != 0xaa || data[0] != 0x55 {
		t.Error("the write did not reach the file")
	}
}

// floppyCommand writes the go byte as the processor does and runs until the
// controller has taken it
func floppyCommand(t *testing.T, l *Lisa, cmd uint8) {
	t.Helper()
	l.floppy.access(1, true, cmd)
	for i := 0; i < 1000 && l.floppy.shared[fdGoByte] != 0; i++ {
		l.cycles += cyclesPerLine
		l.floppy.tick()
	}
	if l.floppy.shared[fdGoByte] != 0 {
		t.Fatalf("command $%02x not taken", cmd)
	}
}

func TestFloppyReadsASector(t *testing.T) {
	l := testLisa(t)
	d := blankDiskette(1)
	block := d.blockOf(2, 0, 3)
	d.tags[block*disketteTagSize+4] = 0xaa
	d.data[block*blockSize+511] = 0x77
	l.floppy.insert(d)
	f := l.floppy

	if f.shared[fdRomVer] != romVersionLisa2 || f.shared[fdDriveType] != driveTypeOneSony {
		t.Error("the self test results are not there")
	}

	f.shared[fdFunction] = 0x80 // the interrupts of the Sony
	floppyCommand(t, l, fdCmdEnableInts)
	if !f.interruptAsserted() {
		t.Error("the diskette in place does not interrupt")
	}
	f.shared[fdFunction] = 0xff
	floppyCommand(t, l, fdCmdClearStatus)
	if f.interruptAsserted() {
		t.Error("the interrupt was not cleared")
	}

	f.shared[fdDrive] = sonyDrive
	f.shared[fdSide] = 0
	f.shared[fdTrack] = 2
	f.shared[fdSector] = 3
	f.shared[fdFunction] = fdFuncRead
	floppyCommand(t, l, fdCmdExecute)
	for i := 0; i < 1000 && !f.interruptAsserted(); i++ {
		l.cycles += cyclesPerLine
		f.tick()
	}
	if !f.interruptAsserted() {
		t.Fatal("the read did not finish")
	}
	if f.shared[fdStatus] != 0 {
		t.Errorf("status %v", f.shared[fdStatus])
	}
	if f.shared[fdBuffer+4] != 0xaa || f.shared[fdData+511] != 0x77 {
		t.Error("the sector is not in the buffer")
	}
}

func TestFloppyWithoutADiskette(t *testing.T) {
	l := testLisa(t)
	f := l.floppy
	f.shared[fdDrive] = sonyDrive
	f.shared[fdFunction] = fdFuncRead
	floppyCommand(t, l, fdCmdExecute)
	if f.shared[fdStatus] != fdErrNoDisk {
		t.Errorf("status %v, want no disk", f.shared[fdStatus])
	}
}

// The driver of the Office System looks at the shared RAM, not only at the
// interrupts, to know if there is a diskette and what the mask is
func TestFloppySharedRAMShowsTheDiskette(t *testing.T) {
	l := testLisa(t)
	f := l.floppy
	if f.shared[fdDiskIn] != 0 || f.shared[fdDriveOK] != 0xff {
		t.Errorf("empty drive: disk in $%02x, drive $%02x",
			f.shared[fdDiskIn], f.shared[fdDriveOK])
	}
	f.insert(blankDiskette(1))
	if f.shared[fdDiskIn] != 0xff {
		t.Error("the diskette is not shown in place")
	}

	f.shared[fdFunction] = 0x80
	floppyCommand(t, l, fdCmdEnableInts)
	if f.shared[fdIntMask] != 0x80 || f.shared[fdIntMasked] != 0x80 {
		t.Errorf("mask $%02x, masked $%02x, want $80 for the diskette going in",
			f.shared[fdIntMask], f.shared[fdIntMasked])
	}

	f.shared[fdDrive] = sonyDrive
	f.shared[fdFunction] = fdFuncUnclamp
	floppyCommand(t, l, fdCmdExecute)
	if f.shared[fdDiskIn] != 0 {
		t.Error("the diskette is still shown after the eject")
	}
}
