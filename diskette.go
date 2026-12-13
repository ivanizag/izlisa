package izlisa

import (
	"encoding/binary"
	"fmt"
	"os"
)

/*
A diskette for the Sony drive of the Lisa 2: 512 byte blocks, each with a
12 byte tag the Lisa file system depends on. The images are Disk Copy 4.2,
which keeps the tags after the data, or bare data with no tags at all.

The Disk Copy 4.2 header, big endian, 84 bytes:

	0   the name, a Pascal string of up to 63 characters
	64  the size of the data
	68  the size of the tags
	72  the checksum of the data
	76  the checksum of the tags
	80  the disk format: 0 400K, 1 800K
	81  the format byte: $02 for the Lisa
	82  $0100

A 400K diskette is 80 tracks on one side, in five zones of 16 tracks with
12, 11, 10, 9 and 8 sectors; an 800K one has the two sides of each track
one after the other.
*/

const (
	blockSize      = 512
	tagSize        = 12
	dc42HeaderSize = 84
	dc42Magic      = 0x0100

	sonyTracks = 80
)

type diskette struct {
	filename string
	data     []uint8
	tags     []uint8
	blocks   int
	sides    int
	readOnly bool
	dirty    bool

	// name is the name in the Disk Copy header, kept to write it back
	name string
	dc42 bool
}

func loadDiskette(filename string) (*diskette, error) {
	raw, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	d := &diskette{filename: filename}
	if err := d.parse(raw); err != nil {
		return nil, fmt.Errorf("%v: %w", filename, err)
	}
	d.readOnly = !isWritable(filename)
	return d, nil
}

func isWritable(filename string) bool {
	f, err := os.OpenFile(filename, os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func (d *diskette) parse(raw []uint8) error {
	data := raw
	var tags []uint8
	if len(raw) >= dc42HeaderSize &&
		binary.BigEndian.Uint16(raw[82:]) == dc42Magic {
		dataSize := int(binary.BigEndian.Uint32(raw[64:]))
		tagsSize := int(binary.BigEndian.Uint32(raw[68:]))
		if dc42HeaderSize+dataSize+tagsSize > len(raw) {
			return fmt.Errorf("the Disk Copy image is cut short")
		}
		nameLength := min(int(raw[0]), 63)
		d.name = string(raw[1 : 1+nameLength])
		d.dc42 = true
		data = raw[dc42HeaderSize : dc42HeaderSize+dataSize]
		tags = raw[dc42HeaderSize+dataSize : dc42HeaderSize+dataSize+tagsSize]
	}

	switch len(data) {
	case 400 * 1024:
		d.sides = 1
	case 800 * 1024:
		d.sides = 2
	default:
		return fmt.Errorf("a Sony diskette has 400K or 800K, not %v bytes", len(data))
	}
	d.blocks = len(data) / blockSize
	d.data = append([]uint8(nil), data...)
	d.tags = make([]uint8, d.blocks*tagSize)
	copy(d.tags, tags)
	return nil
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

func (d *diskette) read(block int, tag []uint8, data []uint8) {
	copy(tag, d.tags[block*tagSize:])
	copy(data, d.data[block*blockSize:(block+1)*blockSize])
}

func (d *diskette) write(block int, tag []uint8, data []uint8) {
	copy(d.tags[block*tagSize:(block+1)*tagSize], tag)
	copy(d.data[block*blockSize:(block+1)*blockSize], data)
	d.dirty = true
}

// flush writes the diskette back to its file if it changed
func (d *diskette) flush() error {
	if !d.dirty || d.readOnly {
		return nil
	}
	var out []uint8
	if d.dc42 {
		out = d.buildDC42()
	} else {
		out = d.data
	}
	if err := os.WriteFile(d.filename, out, 0644); err != nil {
		return err
	}
	d.dirty = false
	return nil
}

func (d *diskette) buildDC42() []uint8 {
	out := make([]uint8, dc42HeaderSize, dc42HeaderSize+len(d.data)+len(d.tags))
	out[0] = uint8(len(d.name))
	copy(out[1:64], d.name)
	binary.BigEndian.PutUint32(out[64:], uint32(len(d.data)))
	binary.BigEndian.PutUint32(out[68:], uint32(len(d.tags)))
	binary.BigEndian.PutUint32(out[72:], dc42Checksum(d.data))
	// The checksum of the tags leaves out the tag of the first block
	binary.BigEndian.PutUint32(out[76:], dc42Checksum(d.tags[tagSize:]))
	if d.sides == 2 {
		out[80] = 1
	}
	out[81] = 0x02
	binary.BigEndian.PutUint16(out[82:], dc42Magic)
	out = append(out, d.data...)
	return append(out, d.tags...)
}

// dc42Checksum adds the big endian words and rotates right after each
func dc42Checksum(data []uint8) uint32 {
	sum := uint32(0)
	for i := 0; i+1 < len(data); i += 2 {
		sum += uint32(binary.BigEndian.Uint16(data[i:]))
		sum = sum>>1 | sum<<31
	}
	return sum
}
