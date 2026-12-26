package izlisa

import (
	"fmt"
	"os"
)

// DiskInfo is what a disk image is, from the file itself, see files.go
type DiskInfo struct {
	// Diskette is a diskette, and not a hard disk
	Diskette bool
	// Mac is a disk for the Macintosh XL
	Mac bool
	// Blocks are its blocks, of 512 bytes
	Blocks int
}

// ExamineDisk looks at a disk image, and fails with what is none
func ExamineDisk(filename string) (*DiskInfo, error) {
	file, err := examineFile(filename)
	if err != nil {
		return nil, err
	}
	tagSize := profileTagSize
	switch file.kind {
	case fileBootRom:
		return nil, fmt.Errorf("%v is a boot ROM, not a disk", filename)
	case fileDiskette:
		tagSize = disketteTagSize
	}
	image, err := loadBlockImage(filename, tagSize)
	if err != nil {
		return nil, err
	}
	return &DiskInfo{Diskette: file.kind == fileDiskette, Mac: file.mac, Blocks: image.blocks}, nil
}

// CreateDiskette makes the image of a blank diskette of 400K, for the Lisa to
// initialize, as Disk Copy 4.2. There can't be a file with its name.
func CreateDiskette(filename string) error {
	if err := checkMissing(filename); err != nil {
		return err
	}
	image := newBlockImage(disketteBytes400K/blockSize, disketteTagSize)
	image.filename = filename
	image.name = "Blank"
	image.dirty = true
	return image.flush()
}

// CreateHardDisk makes the image of a blank hard disk of 5 or 10Mb, for a
// ProFile or, that of 10Mb, a Widget. There can't be a file with its name.
func CreateHardDisk(filename string, mb int) error {
	if mb != 5 && mb != 10 {
		return fmt.Errorf("a hard disk is of 5 or 10 Mb, not %v", mb)
	}
	if err := checkMissing(filename); err != nil {
		return err
	}
	_, err := openProfile(filename, mb)
	return err
}

func checkMissing(filename string) error {
	_, err := os.Stat(filename)
	if err == nil {
		return fmt.Errorf("%v: %w", filename, os.ErrExist)
	}
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
