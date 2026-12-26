package izlisa

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestNewDisks(t *testing.T) {
	folder := t.TempDir()
	for _, c := range []struct {
		name     string
		create   func(string) error
		diskette bool
		blocks   int
	}{
		{"diskette.dc42", CreateDiskette, true, 800},
		{"5.dc42", func(f string) error { return CreateHardDisk(f, 5) }, false, profileBlocks},
		{"10.image", func(f string) error { return CreateHardDisk(f, 10) }, false, profile10Blocks},
	} {
		filename := filepath.Join(folder, c.name)
		if err := c.create(filename); err != nil {
			t.Fatal(err)
		}
		if err := c.create(filename); !errors.Is(err, os.ErrExist) {
			t.Errorf("%v made over the one there: %v", c.name, err)
		}
		info, err := ExamineDisk(filename)
		if err != nil {
			t.Fatal(err)
		}
		if want := (DiskInfo{Diskette: c.diskette, Blocks: c.blocks}); *info != want {
			t.Errorf("%v is %v, not %v", c.name, *info, want)
		}
	}

	rom := filepath.Join(folder, "rom.bin")
	os.WriteFile(rom, make([]uint8, romSize), 0o600)
	if _, err := ExamineDisk(rom); err == nil {
		t.Error("a ROM is no disk")
	}
}
