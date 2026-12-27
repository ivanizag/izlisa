package izlisa

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

// lisaDisk is a disk with the boot tag, a tag and data of its own in each block
func lisaDisk(blocks int, tagSize int) *blockImage {
	image := newBlockImage(blocks, tagSize)
	for i := 0; i < blocks; i++ {
		binary.BigEndian.PutUint32(image.tags[i*tagSize:], uint32(i))
		binary.BigEndian.PutUint32(image.data[i*blockSize:], uint32(i))
	}
	binary.BigEndian.PutUint16(image.tags[4:], bootTag)
	return image
}

func sameBlocks(t *testing.T, got, want *blockImage) {
	t.Helper()
	if got.blocks != want.blocks || string(got.data) != string(want.data) || string(got.tags) != string(want.tags) {
		t.Errorf("%v: %v blocks, and not the same %v", got.filename, got.blocks, want.blocks)
	}
}

// The format is that of the file, whatever its name
func TestImageFormatIsNotItsName(t *testing.T) {
	for _, blocks := range []int{profileBlocks, profile10Blocks} {
		disk := lisaDisk(blocks, profileTagSize)
		for format, raw := range map[string][]uint8{"whole": disk.buildWhole(), "dc42": disk.buildDC42()} {
			for _, name := range []string{"lisa.img", "lisa.image", "lisa.dc42", "lisa"} {
				filename := filepath.Join(t.TempDir(), name)
				if err := os.WriteFile(filename, raw, 0644); err != nil {
					t.Fatal(err)
				}
				image, err := openProfile(filename, 10)
				if err != nil {
					t.Errorf("%v as %v: %v", format, name, err)
					continue
				}
				sameBlocks(t, image, disk)
				if image.whole != (format == "whole") || image.dc42 != (format == "dc42") {
					t.Errorf("%v as %v: whole %v, dc42 %v", format, name, image.whole, image.dc42)
				}
				if file, err := examineFile(filename); err != nil || file.kind != fileHardDisk || file.mac {
					t.Errorf("%v as %v: %+v, %v", format, name, file, err)
				}
				// It is written as it was
				image.dirty = true
				if err := image.flush(); err != nil {
					t.Fatal(err)
				}
				if again, _ := os.ReadFile(filename); string(again) != string(raw) {
					t.Errorf("%v as %v: written another way", format, name)
				}
			}
		}
	}
}

// Issue 36: a disk of the Lisa on a bare image lost its tags, and did not
// start again
func TestBareImageKeepsTheTagsOfTheLisa(t *testing.T) {
	for _, c := range []struct{ blocks, tagSize int }{
		{profileBlocks, profileTagSize}, {profile10Blocks, profileTagSize}, {20216, profileTagSize},
		{800, disketteTagSize}, {1600, disketteTagSize},
	} {
		filename := writeFile(t, "bare.img", c.blocks*blockSize, macVolume)
		image, err := loadBlockImage(filename, c.tagSize)
		if err != nil {
			t.Fatal(err)
		}
		if image.blocks != c.blocks || image.whole || image.dc42 {
			t.Fatalf("%v bare blocks taken for %v", c.blocks, image.blocks)
		}
		disk := lisaDisk(c.blocks, c.tagSize)
		for i := 0; i < c.blocks; i++ {
			image.write(i, disk.tags[i*c.tagSize:(i+1)*c.tagSize], disk.data[i*blockSize:(i+1)*blockSize])
		}
		if err := image.flush(); err != nil {
			t.Fatal(err)
		}
		again, err := loadBlockImage(filename, c.tagSize)
		if err != nil {
			t.Fatal(err)
		}
		sameBlocks(t, again, disk)
	}
}

// One of the Macintosh is still bare, for the others that read it
func TestBareImageOfTheMacintoshIsStillBare(t *testing.T) {
	for _, c := range []struct{ blocks, tagSize int }{{800, disketteTagSize}, {profile10Blocks, profileTagSize}} {
		filename := writeFile(t, "mac.dsk", c.blocks*blockSize, macVolume)
		image, err := loadBlockImage(filename, c.tagSize)
		if err != nil {
			t.Fatal(err)
		}
		tag := make([]uint8, c.tagSize)
		tag[3], tag[5] = 7, 1
		image.write(9, tag, make([]uint8, blockSize))
		if err := image.flush(); err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(filename); err != nil || info.Size() != int64(c.blocks*blockSize) {
			t.Errorf("%v blocks: %v, %v", c.blocks, info.Size(), err)
		}
	}
}
