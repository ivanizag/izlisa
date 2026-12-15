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

func TestDskDisketteWritesBackBare(t *testing.T) {
	// A .dsk of the Macintosh: the 409,600 bytes of the blocks, no header,
	// no tags, and it stays so when written back
	filename := filepath.Join(t.TempDir(), "macpaint.dsk")
	if err := os.WriteFile(filename, make([]uint8, 800*blockSize), 0644); err != nil {
		t.Fatal(err)
	}
	d, err := loadDiskette(filename)
	if err != nil {
		t.Fatal(err)
	}
	if d.sides != 1 {
		t.Errorf("%v sides, a 400K diskette has 1", d.sides)
	}
	tag := make([]uint8, disketteTagSize)
	data := make([]uint8, blockSize)
	data[0], data[blockSize-1] = 0x4c, 0x59
	d.write(799, tag, data)
	if err := d.flush(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 800*blockSize || raw[799*blockSize] != 0x4c || raw[len(raw)-1] != 0x59 {
		t.Errorf("written back as %v bytes, not the bare blocks", len(raw))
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

// LisaTest sends $88 so the controller leaves the shared RAM alone while it
// tests it, and then $69 and $96 to start it again from cold
func TestFloppyWaitsInROMUntilTheColdStart(t *testing.T) {
	l := testLisa(t)
	f := l.floppy
	floppyCommand(t, l, fdCmdWaitInROM)
	if f.alive() {
		t.Error("DSKDIAG high while waiting in ROM")
	}
	f.access(1, true, fdCmdExecute)
	for range 100 {
		l.cycles += cyclesPerLine
		f.tick()
	}
	if f.shared[fdGoByte] != fdCmdExecute {
		t.Error("the go byte was taken while waiting in ROM")
	}

	f.shared[fdRomVer] = 0x55
	f.access(1, true, fdColdStart1)
	f.access(1, true, fdColdStart2)
	for i := 0; i < 1000 && !f.alive(); i++ {
		l.cycles += cyclesPerLine
		f.tick()
	}
	if !f.alive() {
		t.Fatal("DSKDIAG still low after the cold start")
	}
	if f.shared[fdRomVer] != romVersionLisa2 {
		t.Error("the self test results are not there again")
	}
	f.shared[fdFunction] = 0x80
	floppyCommand(t, l, fdCmdEnableInts)
}

// LisaTest has the 6504 run a routine that takes the shared RAM away from the
// processor, and waits for the bus error
func TestFloppyTakesItsRAMAway(t *testing.T) {
	l := testLisa(t)
	mm := l.mm
	mm.setup = false
	mm.mmu.limit[0][126] = 0x900
	f := l.floppy
	copy(f.shared[0x1f4:], []uint8{0x8d, 0x19, 0x04, 0xa2, 0xff, 0xca, 0xd0, 0xfd, 0x8d, 0x18, 0x04, 0x60})
	f.shared[fdFunction] = 0xf4
	f.shared[fdDrive] = 0x01
	f.access(1, true, fdCmdCall)
	for i := 0; i < 1000 && !f.away(); i++ {
		l.cycles += cyclesPerLine
		f.tick()
	}
	if _, ok := mm.ReadBus(supervisorData, 0xfc_c001); ok {
		t.Fatal("the shared RAM answers while the 6504 has it")
	}
	l.cycles += fdTakeRAMCycles
	if _, ok := mm.ReadBus(supervisorData, 0xfc_c001); !ok {
		t.Error("the shared RAM does not come back")
	}
}

// A byte written at the even address of a byte of the shared RAM is on both
// halves of the bus, and the RAM takes it
func TestFloppyTakesEvenByteWrites(t *testing.T) {
	l := testLisa(t)
	l.mm.setup = false
	l.mm.mmu.limit[0][126] = 0x900
	l.mm.WriteBus(supervisorData, 0xfc_c006, 0x42)
	if l.floppy.shared[fdSide] != 0x42 {
		t.Error("the byte written at the even address is not there")
	}
	writeWord(l.mm, 0xfc_c006, 0x1234)
	if l.floppy.shared[fdSide] != 0x34 {
		t.Errorf("a word write left $%02x, want its low byte", l.floppy.shared[fdSide])
	}
}

func testLisa210(t *testing.T) *Lisa {
	t.Helper()
	config := NewConfiguration()
	config.Model = Model210
	return newLisa(config, make([]uint8, romSize))
}

// floppyRun lets the time pass for the controller
func floppyRun(l *Lisa, cycles uint64) {
	for end := l.cycles + cycles; l.cycles < end; {
		l.cycles += cyclesPerLine
		l.floppy.tick()
	}
}

// After the cold start the controller of the 2/10 keeps DSKDIAG high, then
// drops it for its self test, and raises it again: LisaTest waits for each
func TestFloppyColdStartOnThe210(t *testing.T) {
	l := testLisa210(t)
	f := l.floppy
	floppyCommand(t, l, fdCmdWaitInROM)
	f.access(1, true, fdColdStart1)
	f.access(1, true, fdColdStart2)
	floppyRun(l, fdColdReadyCycles/2)
	if !f.alive() {
		t.Error("DSKDIAG low before the self test")
	}
	floppyRun(l, fdColdReadyCycles/2+cyclesPerLine)
	if f.alive() {
		t.Error("DSKDIAG high during the self test")
	}
	floppyRun(l, fdSelfTestCycles)
	if !f.alive() {
		t.Error("DSKDIAG low after the self test")
	}
	if f.shared[fdRomVer] != romVersionLisa210 {
		t.Errorf("ROM version $%02x", f.shared[fdRomVer])
	}
}

// LisaTest's routine for the 2/10 drops DSKDIAG, raises it, drops it again
// for long, and raises it, with the go byte there until it returns
func TestFloppyDiagRoutineOnThe210(t *testing.T) {
	l := testLisa210(t)
	f := l.floppy
	copy(f.shared[0x300:], []uint8{0x8d, 0x1c, 0x08, 0xa2, 0x80, 0x86, 0x00})
	f.shared[fdFunction] = 0x00
	f.shared[fdDrive] = 0x03
	f.access(1, true, fdCmdCall)
	var levels []bool
	for f.shared[fdGoByte] != 0 && l.cycles < 10*CPUClockHz {
		if alive := f.alive(); len(levels) == 0 || levels[len(levels)-1] != alive {
			levels = append(levels, alive)
		}
		floppyRun(l, machineCycle*100)
	}
	if f.shared[fdGoByte] != 0 || !f.alive() {
		t.Fatal("the routine does not end")
	}
	if want := []bool{false, true, false}; len(levels) != len(want) ||
		levels[0] != want[0] || levels[1] != want[1] || levels[2] != want[2] {
		t.Errorf("DSKDIAG went %v, want low, high, low and then high", levels)
	}
}

// The controller of the 2/10 has its I/O at $0800: its routine to take the
// RAM starts with STA $0819
func TestFloppyTakesItsRAMAwayOnThe210(t *testing.T) {
	l := testLisa210(t)
	f := l.floppy
	copy(f.shared[0x1f4:], []uint8{0x8d, 0x19, 0x08, 0xa2, 0xff, 0xca, 0xd0, 0xfd, 0x8d, 0x18, 0x08, 0x60})
	f.shared[fdFunction] = 0xf4
	f.shared[fdDrive] = 0x01
	f.access(1, true, fdCmdCall)
	for i := 0; i < 1000 && !f.away(); i++ {
		floppyRun(l, cyclesPerLine)
	}
	if !f.away() {
		t.Error("the 2/10's controller keeps its RAM")
	}
}

func testLisaXL(t *testing.T) *Lisa {
	t.Helper()
	config := NewConfiguration()
	config.Model = ModelXL
	return newLisa(config, make([]uint8, romSize))
}

// MacWorks XL loads a routine that calls ReadWp in the controller's ROM and
// leaves in the byte 8 if the diskette is write protected
func TestFloppyMacWorksWriteProtect(t *testing.T) {
	routine := []uint8{0x20, 0x02, 0x13, 0xa9, 0x00, 0xaa, 0xb0, 0x01, 0xca, 0x86, 0x08, 0x85, 0x06, 0x60}
	for _, protected := range []bool{false, true} {
		l := testLisaXL(t)
		f := l.floppy
		d := blankDiskette(1)
		d.readOnly = protected
		f.insert(d)
		copy(f.shared[0x200:], routine)
		f.shared[fdFunction] = 0x00
		f.shared[fdDrive] = 0x02
		f.shared[fdMacWorksWpDone] = 0xff
		f.access(1, true, fdCmdCall)
		for i := 0; i < 1000 && f.shared[fdMacWorksWpDone] != 0; i++ {
			floppyRun(l, cyclesPerLine)
		}
		if f.shared[fdMacWorksWpDone] != 0 {
			t.Fatal("the routine never ends")
		}
		want := uint8(0)
		if protected {
			want = 0xff
		}
		if got := f.shared[fdMacWorksWpResult]; got != want {
			t.Errorf("protected %v: the byte 8 is $%02x, not $%02x", protected, got, want)
		}
	}
}
