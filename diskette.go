package izlisa

import "fmt"

/*
A diskette for the Sony drive of the Lisa 2, an image of 512 byte blocks
with 12 byte tags, see image.go.

A 400K diskette is 80 tracks on one side, in five zones of 16 tracks with
12, 11, 10, 9 and 8 sectors; an 800K one has the two sides of each track
one after the other.
*/

const (
	disketteTagSize = 12
	sonyTracks      = 80
)

type diskette struct {
	*blockImage
	sides int
}

func loadDiskette(filename string) (*diskette, error) {
	image, err := loadBlockImage(filename, disketteTagSize)
	if err != nil {
		return nil, err
	}
	return newDiskette(image)
}

func newDiskette(image *blockImage) (*diskette, error) {
	switch image.blocks {
	case 800:
		return &diskette{blockImage: image, sides: 1}, nil
	case 1600:
		image.diskFormat = 1
		return &diskette{blockImage: image, sides: 2}, nil
	}
	return nil, fmt.Errorf("%v: a Sony diskette has 400K or 800K, not %v blocks",
		image.filename, image.blocks)
}

// sectorsInTrack is the number of sectors of a track of the Sony drive
func sectorsInTrack(track int) int {
	return 12 - track/16
}

// blockOf finds the block of a sector, or -1 if there is no such sector
func (d *diskette) blockOf(track int, side int, sector int) int {
	if track < 0 || track >= sonyTracks || side < 0 || side >= d.sides ||
		sector < 0 || sector >= sectorsInTrack(track) {
		return -1
	}
	block := 0
	for t := 0; t < track; t++ {
		block += sectorsInTrack(t) * d.sides
	}
	return block + side*sectorsInTrack(track) + sector
}
