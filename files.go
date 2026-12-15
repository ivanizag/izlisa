package izlisa

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
)

/*
Working out what a file named on the command line is from the file itself, so
that it goes where it belongs without an option to say which is which.

A boot ROM is 16Kb, and says its revision in its last words: $0248 for H,
$0341 for the 3A of the Macintosh XL. A Disk Copy 4.2 image says the size of
its data in its header, and an image of 400K or 800K is a diskette; a bare
image is told by its size the same way. A .image is a hard disk, and so is any
other image bigger than a diskette: a ProFile or a Widget, the same blocks to
the files here.

An image is for the Macintosh XL if it has a Macintosh file system, whose
volume starts in block 2 with $D2D7 (MFS) or $4244 (HFS), or has MacWorks XL
in it: its diskette, and a hard disk it was installed on with Hard Disk
Install, carry MACWORKS XL in capitals, which the Office System, that talks
of MacWorks, does not.
*/

type fileKind int

const (
	fileDiskette fileKind = iota
	fileHardDisk
	fileBootRom
)

type examinedFile struct {
	kind fileKind
	// mac is for a Macintosh XL: a Macintosh disk, or MacWorks XL
	mac bool
	// rom3A is the boot ROM of the Macintosh XL
	rom3A bool
}

const (
	disketteBytes400K = 800 * blockSize
	disketteBytes800K = 1600 * blockSize

	romVersionOffset = 0x3ffc
	romVersion3A     = 0x0341

	mfsSignature = 0xd2d7
	hfsSignature = 0x4244
)

var macWorksMarker = []uint8("MACWORKS XL")

func examineFile(filename string) (examinedFile, error) {
	raw, err := os.ReadFile(filename)
	if err != nil {
		return examinedFile{}, fmt.Errorf("%w; a missing hard disk is made blank with -profile or -widget", err)
	}
	if len(raw) == romSize {
		version := binary.BigEndian.Uint16(raw[romVersionOffset:])
		return examinedFile{kind: fileBootRom, rom3A: version == romVersion3A}, nil
	}

	data := raw
	kind := fileHardDisk
	switch {
	case isWholeImage(filename):
		// Each block whole, tag first: the data of block 2 is after the
		// tags and data of the two before it
		whole := profileTagSize + blockSize
		data = raw[min(len(raw), 2*whole+profileTagSize):]
	case len(raw) >= dc42HeaderSize && binary.BigEndian.Uint16(raw[82:]) == dc42Magic:
		size := int(binary.BigEndian.Uint32(raw[64:]))
		data = raw[dc42HeaderSize:min(len(raw), dc42HeaderSize+size)]
		if size == disketteBytes400K || size == disketteBytes800K {
			kind = fileDiskette
		}
		data = data[min(len(data), 2*blockSize):]
	case len(raw) == disketteBytes400K || len(raw) == disketteBytes800K:
		kind = fileDiskette
		data = raw[2*blockSize:]
	case len(raw) > disketteBytes800K && len(raw)%blockSize == 0:
		data = raw[2*blockSize:]
	default:
		return examinedFile{}, fmt.Errorf("%v: %v bytes is not a diskette, a hard disk or a boot ROM",
			filename, len(raw))
	}
	mac := false
	if len(data) >= 2 {
		signature := binary.BigEndian.Uint16(data)
		mac = signature == mfsSignature || signature == hfsSignature
	}
	mac = mac || bytes.Contains(raw, macWorksMarker)
	return examinedFile{kind: kind, mac: mac}, nil
}
