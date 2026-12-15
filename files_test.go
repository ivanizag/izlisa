package izlisa

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// writeFile writes a file of the size given in a folder of the test, with
// what put does to it
func writeFile(t *testing.T, name string, size int, put func([]uint8)) string {
	t.Helper()
	data := make([]uint8, size)
	if put != nil {
		put(data)
	}
	filename := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(filename, data, 0644); err != nil {
		t.Fatal(err)
	}
	return filename
}

func macVolume(data []uint8) {
	binary.BigEndian.PutUint16(data[2*blockSize:], mfsSignature)
}

func rom3A(data []uint8) {
	binary.BigEndian.PutUint16(data[romVersionOffset:], romVersion3A)
}

func TestExamineFile(t *testing.T) {
	dc42 := filepath.Join(t.TempDir(), "lisa.dc42")
	if err := os.WriteFile(dc42, blankDiskette(1).buildDC42(), 0644); err != nil {
		t.Fatal(err)
	}
	profile := newBlockImage(19456, profileTagSize)
	profileDC42 := filepath.Join(t.TempDir(), "profile.dc42")
	if err := os.WriteFile(profileDC42, profile.buildDC42(), 0644); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name     string
		filename string
		kind     fileKind
		mac      bool
		rom3A    bool
	}{
		{"Disk Copy diskette", dc42, fileDiskette, false, false},
		{"Disk Copy hard disk", profileDC42, fileHardDisk, false, false},
		{"bare 400K", writeFile(t, "lisa.dsk", disketteBytes400K, nil), fileDiskette, false, false},
		{"bare 800K Mac", writeFile(t, "mac.dsk", disketteBytes800K, macVolume), fileDiskette, true, false},
		{"bare hard disk", writeFile(t, "hd.img", 9728*blockSize, nil), fileHardDisk, false, false},
		{".image", writeFile(t, "hd.image", 9728*(blockSize+profileTagSize), nil), fileHardDisk, false, false},
		{"MacWorks", writeFile(t, "mw.dsk", disketteBytes400K, func(d []uint8) { copy(d[5000:], macWorksMarker) }),
			fileDiskette, true, false},
		{"ROM H", writeFile(t, "h.bin", romSize, nil), fileBootRom, false, false},
		{"ROM 3A", writeFile(t, "3a.bin", romSize, rom3A), fileBootRom, false, true},
	}
	for _, c := range cases {
		file, err := examineFile(c.filename)
		if err != nil {
			t.Errorf("%v: %v", c.name, err)
			continue
		}
		if file.kind != c.kind || file.mac != c.mac || file.rom3A != c.rom3A {
			t.Errorf("%v: %+v", c.name, file)
		}
	}
	if _, err := examineFile(writeFile(t, "odd.bin", 1000, nil)); err == nil {
		t.Error("1000 bytes taken for a disk")
	}
	if _, err := examineFile(filepath.Join(t.TempDir(), "missing.dc42")); err == nil {
		t.Error("a missing file taken")
	}
}

// settled is the configuration of the options set by options, and the files
func settled(t *testing.T, options func(*Configuration), files ...string) *Configuration {
	t.Helper()
	c := NewConfiguration()
	if options != nil {
		options(c)
	}
	if err := c.AddFiles(files); err != nil {
		t.Fatal(err)
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTheModelOfTheFiles(t *testing.T) {
	lisa := writeFile(t, "lisa.dsk", disketteBytes400K, nil)
	mac := writeFile(t, "mac.dsk", disketteBytes400K, macVolume)
	rom := writeFile(t, "3a.bin", romSize, rom3A)
	if c := settled(t, nil, lisa); c.Model != Model25 {
		t.Errorf("a Lisa diskette makes a %v", c.Model)
	}
	if c := settled(t, nil, lisa, mac); c.Model != ModelXL || len(c.Diskettes) != 2 {
		t.Errorf("a Mac diskette makes a %v with %v diskettes", c.Model, c.Diskettes)
	}
	if c := settled(t, nil, rom); c.Model != ModelXL || c.RomFile != rom {
		t.Errorf("the ROM 3A makes a %v with ROM %v", c.Model, c.RomFile)
	}
	if c := settled(t, func(c *Configuration) { c.Widget = "w.dc42" }); c.Model != Model210 {
		t.Errorf("-widget makes a %v", c.Model)
	}
	if c := settled(t, func(c *Configuration) { c.Model = Model210 }, mac); c.Model != Model210 {
		t.Errorf("-model 2/10 with a Mac diskette makes a %v", c.Model)
	}

	c := NewConfiguration()
	c.Model = Model25
	if err := c.AddFiles([]string{rom}); err != nil {
		t.Fatal(err)
	}
	if c.Validate() == nil {
		t.Error("the ROM 3A taken on a 2/5")
	}
	c = NewConfiguration()
	c.RomFile = rom
	if c.AddFiles([]string{writeFile(t, "h.bin", romSize, nil)}) == nil {
		t.Error("two boot ROMs taken")
	}
}

func TestTheHardDisksOfTheFiles(t *testing.T) {
	a := writeFile(t, "a.img", 9728*blockSize, nil)
	b := writeFile(t, "b.img", 9728*blockSize, nil)
	c3 := writeFile(t, "c.img", 9728*blockSize, nil)

	c := settled(t, nil, a, b, c3)
	if c.Profile != a || c.Slots[0] != "parallel,lower=profile:"+b+",upper=profile:"+c3 {
		t.Errorf("2/5: ProFile %v, slot 1 %q", c.Profile, c.Slots[0])
	}
	c = settled(t, func(c *Configuration) { c.Model = ModelXL }, a)
	if c.Widget != a || c.Profile != "" {
		t.Errorf("XL: Widget %v, ProFile %v", c.Widget, c.Profile)
	}
	c = settled(t, func(c *Configuration) {
		c.Model = Model210
		c.Widget = "w.dc42"
		c.Profile = "p.dc42"
		c.ParallelPrinter = "page"
		c.Slots[0] = "parallel"
	}, a)
	if c.Slots[1] != "parallel,lower=profile:p.dc42,upper=profile:"+a ||
		c.Slots[2] != "parallel,lower=imagewriter:page" || c.ParallelPrinter != "" {
		t.Errorf("2/10: slots %q", c.Slots)
	}
}

func TestTheDiskettesGoInOneAfterTheOther(t *testing.T) {
	first := writeFile(t, "1.dsk", disketteBytes400K, nil)
	second := writeFile(t, "2.dsk", disketteBytes400K, nil)
	l := newLisa(NewConfiguration(), make([]uint8, romSize))
	if err := l.loadDiskettes([]string{first, second, first}); err != nil {
		t.Fatal(err)
	}
	tag := make([]uint8, disketteTagSize)
	data := make([]uint8, blockSize)
	data[0] = 0x31
	l.floppy.disk.write(5, tag, data)
	l.floppy.eject()
	if l.HasDiskette() {
		t.Fatal("the next diskette went in at once")
	}
	l.cycles += disketteSwapCycles
	l.floppy.tick()
	if !l.HasDiskette() || l.floppy.disk.filename != second {
		t.Fatal("the second diskette did not go in after the eject")
	}

	// The first again, with what was written to it
	l.floppy.eject()
	l.cycles += disketteSwapCycles
	l.floppy.tick()
	if !l.HasDiskette() || l.floppy.disk.filename != first || len(l.floppy.queue) != 0 {
		t.Fatal("the first diskette did not go in again")
	}
	l.floppy.disk.read(5, tag, data)
	if data[0] != 0x31 {
		t.Error("the first diskette came back without what was written to it")
	}
}

func TestADisketteInsertedByHandForgetsTheQueue(t *testing.T) {
	first := writeFile(t, "1.dsk", disketteBytes400K, nil)
	second := writeFile(t, "2.dsk", disketteBytes400K, nil)
	other := writeFile(t, "x.dsk", disketteBytes400K, nil)
	l := newLisa(NewConfiguration(), make([]uint8, romSize))
	if err := l.loadDiskettes([]string{first, second}); err != nil {
		t.Fatal(err)
	}
	l.floppy.eject()
	if err := l.InsertDiskette(other); err != nil {
		t.Fatal(err)
	}
	if n := l.ClearDisketteQueue(); n != 1 {
		t.Errorf("%v queued diskettes forgotten, want 1", n)
	}
	l.floppy.eject()
	l.cycles += disketteSwapCycles
	l.floppy.tick()
	if l.HasDiskette() {
		t.Error("a forgotten diskette went in")
	}
}
