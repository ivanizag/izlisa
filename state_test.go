package izlisa

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// stateMachine is a Lisa 2/5 with two hard disks, one on a card, a diskette and
// a printer, running a program that counts in the memory
func stateMachine(t *testing.T, folder string, change func(c *Configuration)) *Lisa {
	t.Helper()
	c := NewConfiguration()
	c.PramFile = filepath.Join(folder, "pram.bin")
	c.SerialB = "imagewriter:" + filepath.Join(folder, "page")
	c.Diskettes = []string{filepath.Join(folder, "diskette.dc42")}
	hard := []string{filepath.Join(folder, "a.dc42"), filepath.Join(folder, "b.dc42")}
	for _, name := range hard {
		if _, err := os.Stat(name); err != nil {
			if err := CreateHardDisk(name, 5); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := os.Stat(c.Diskettes[0]); err != nil {
		if err := CreateDiskette(c.Diskettes[0]); err != nil {
			t.Fatal(err)
		}
	}
	if err := c.AddFiles(hard); err != nil {
		t.Fatal(err)
	}
	if change != nil {
		change(c)
	}
	rom := make([]uint8, 16*1024)
	copy(rom, []uint8{
		0, 0, 0x20, 0, 0, 0xfe, 0, 8,
		0x52, 0x80, // ADDQ.L #1,D0
		0x60, 0xfc, // BRA back to it
	})
	c.RomFile = filepath.Join(folder, "rom.bin")
	if err := os.WriteFile(c.RomFile, rom, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := c.settle(); err != nil {
		t.Fatal(err)
	}
	l := newLisa(c, rom)
	if err := l.loadDiskettes(c.Diskettes); err != nil {
		t.Fatal(err)
	}
	image, err := openProfile(c.Profile, 5)
	if err != nil {
		t.Fatal(err)
	}
	l.profile.image = image
	if err := errors.Join(l.floppy.loadPram(c.PramFile), l.attachSerialPorts(), l.insertCards()); err != nil {
		t.Fatal(err)
	}
	return l
}

func savedState(t *testing.T, l *Lisa) []uint8 {
	t.Helper()
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := l.SaveState(&out); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// fields is the state without the moment it was saved
func fields(t *testing.T, l *Lisa) []uint8 {
	t.Helper()
	var out bytes.Buffer
	s := &stateWalker{w: &out}
	if s.walk(l); s.err != nil {
		t.Fatal(s.err)
	}
	return out.Bytes()
}

// A machine that is put where another was goes on as it does
func TestState(t *testing.T) {
	folder := t.TempDir()
	l := stateMachine(t, folder, nil)
	l.RunFrames(5)
	l.mm.ram[l.mm.ramStart+77] = 0x5a
	l.mm.badParity[l.mm.ramStart+3] = true
	l.floppy.queue = []string{"another"}
	l.profile.replyWith(widgetReplySysRead, profileStep{widgetDoRead, 7, 3})
	l.profile.image.write(4, make([]uint8, profileTagSize), bytes.Repeat([]uint8{9}, blockSize))
	for _, c := range []uint8("Hello\r\n") {
		l.serialPrinters[0].Transmit(c)
	}

	l.cops.clock.running = false // for the fields not to depend on the time
	state := savedState(t, l)
	m := stateMachine(t, folder, nil)
	if err := m.LoadState(bytes.NewReader(state)); err != nil {
		t.Fatal(err)
	}
	if m.mm.ram[m.mm.ramStart+77] != 0x5a || m.profile.then.block != 7 || m.cpu.GetD(0) == 0 {
		t.Error("the state is not there")
	}
	if !bytes.Equal(fields(t, l), fields(t, m)) {
		t.Error("the machine is not where the other was")
	}
	l.RunFrames(20)
	m.RunFrames(20)
	if !bytes.Equal(fields(t, l), fields(t, m)) {
		t.Error("the machine does not go on as the other")
	}
}

func TestStateRefused(t *testing.T) {
	folder := t.TempDir()
	l := stateMachine(t, folder, nil)
	l.RunFrames(2)
	state := savedState(t, l)

	other := stateMachine(t, folder, func(c *Configuration) { c.RamKb = 512 })
	if err := other.LoadState(bytes.NewReader(state)); !errors.Is(err, ErrStateMachine) {
		t.Errorf("with other memory: %v", err)
	}
	if err := stateMachine(t, folder, nil).LoadState(bytes.NewReader(state[:len(state)/2])); !errors.Is(err, ErrStateDamaged) {
		t.Errorf("cut short: %v", err)
	}
	broken := bytes.Clone(state)
	broken[len(broken)/2] ^= 0x10
	if err := stateMachine(t, folder, nil).LoadState(bytes.NewReader(broken)); !errors.Is(err, ErrStateDamaged) {
		t.Errorf("with a bit changed: %v", err)
	}

	l.profile.image.write(1, make([]uint8, profileTagSize), bytes.Repeat([]uint8{1}, blockSize))
	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := stateMachine(t, folder, nil).LoadState(bytes.NewReader(state)); !errors.Is(err, ErrStateDisks) {
		t.Errorf("with a disk written after it: %v", err)
	}
}

// The diskette is the one that was in the drive, and not the first one
func TestStateDiskette(t *testing.T) {
	folder := t.TempDir()
	other := filepath.Join(folder, "other.dc42")
	if err := CreateDiskette(other); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"", other} {
		l := stateMachine(t, folder, nil)
		l.floppy.disk = nil
		if name != "" {
			if err := l.InsertDiskette(name); err != nil {
				t.Fatal(err)
			}
		}
		m := stateMachine(t, folder, nil)
		if err := m.LoadState(bytes.NewReader(savedState(t, l))); err != nil {
			t.Fatal(err)
		}
		if m.DisketteFile() != name {
			t.Errorf("the diskette is %q, not %q", m.DisketteFile(), name)
		}
	}
}

func TestAdvanceClock(t *testing.T) {
	start := time.Date(2026, 12, 31, 23, 0, 0, 0, time.UTC)
	k := newCopsClock(start)
	k.advance(26*tenthsPerHour, 5*CPUClockHz)
	want := newCopsClock(start.Add(26*time.Hour + 5*time.Second))
	if year, tenths := k.now(5 * CPUClockHz); year != want.year || tenths != want.tenths {
		t.Errorf("the clock is at %v %v, not %v %v", year, tenths, want.year, want.tenths)
	}
}
