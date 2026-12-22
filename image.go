package izlisa

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

/*
A disk image of 512 byte blocks, each with a tag the Lisa file system
depends on: 12 bytes on a diskette, 20 on a ProFile. The images are Disk
Copy 4.2, which keeps the tags after the data; or, named .image, each block
whole, its tag and then its data, from block 0 on, as the ProFile sends
them: the images of Cameo/Aphid, ESProFile and ArcaneByte's emulator,
5,175,296 bytes for a 5 MB ProFile and 10,350,592 for a 10 MB one; or bare
data with no tags.

The Disk Copy 4.2 header, big endian, 84 bytes:

	0   the name, a Pascal string of up to 63 characters
	64  the size of the data
	68  the size of the tags
	72  the checksum of the data
	76  the checksum of the tags, which leaves out the tag of the first block
	80  the disk format: 0 400K, 1 800K
	81  the format byte: $02 for the Lisa
	82  $0100
*/

const (
	blockSize      = 512
	dc42HeaderSize = 84
	dc42Magic      = 0x0100
)

type blockImage struct {
	filename string
	data     []uint8
	tags     []uint8
	tagSize  int
	blocks   int
	readOnly bool
	dirty    bool

	// name is the name in the Disk Copy header, and dc42 whether the file
	// is a Disk Copy image, to write it back the same; whole, whether it
	// is a .image, of blocks with their tags
	name  string
	dc42  bool
	whole bool

	// diskFormat is the byte 80 of the Disk Copy header
	diskFormat uint8

	// accesses counts the blocks read and written, and the formats of a
	// diskette, see DiskAccesses
	accesses uint64
}

func newBlockImage(blocks int, tagSize int) *blockImage {
	return &blockImage{
		data:    make([]uint8, blocks*blockSize),
		tags:    make([]uint8, blocks*tagSize),
		tagSize: tagSize,
		blocks:  blocks,
		dc42:    true,
	}
}

// loadBlockImage reads an image whose blocks carry tags of a size
func loadBlockImage(filename string, tagSize int) (*blockImage, error) {
	raw, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	b := &blockImage{filename: filename, tagSize: tagSize}
	if isWholeImage(filename) {
		err = b.parseWhole(raw)
	} else {
		err = b.parse(raw)
	}
	if err != nil {
		return nil, fmt.Errorf("%v: %w", filename, err)
	}
	b.readOnly = !isWritable(filename)
	return b, nil
}

// isWholeImage says whether a file name is that of an image of whole
// blocks, tag and data: a .image
func isWholeImage(filename string) bool {
	return strings.EqualFold(filepath.Ext(filename), ".image")
}

// parseWhole takes an image of whole blocks, the tag of each and then its
// data
func (b *blockImage) parseWhole(raw []uint8) error {
	size := b.tagSize + blockSize
	if len(raw) == 0 || len(raw)%size != 0 {
		return fmt.Errorf("%v bytes is not a whole number of blocks of %v", len(raw), size)
	}
	b.whole = true
	b.blocks = len(raw) / size
	b.data = make([]uint8, b.blocks*blockSize)
	b.tags = make([]uint8, b.blocks*b.tagSize)
	for i := 0; i < b.blocks; i++ {
		block := raw[i*size : (i+1)*size]
		copy(b.tags[i*b.tagSize:], block[:b.tagSize])
		copy(b.data[i*blockSize:], block[b.tagSize:])
	}
	return nil
}

// buildWhole is the image as whole blocks, the tag of each and then its data
func (b *blockImage) buildWhole() []uint8 {
	out := make([]uint8, 0, len(b.data)+len(b.tags))
	for i := 0; i < b.blocks; i++ {
		out = append(out, b.tags[i*b.tagSize:(i+1)*b.tagSize]...)
		out = append(out, b.data[i*blockSize:(i+1)*blockSize]...)
	}
	return out
}

func isWritable(filename string) bool {
	f, err := os.OpenFile(filename, os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func (b *blockImage) parse(raw []uint8) error {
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
		b.name = string(raw[1 : 1+nameLength])
		b.dc42 = true
		b.diskFormat = raw[80]
		data = raw[dc42HeaderSize : dc42HeaderSize+dataSize]
		tags = raw[dc42HeaderSize+dataSize : dc42HeaderSize+dataSize+tagsSize]
	}
	if len(data) == 0 || len(data)%blockSize != 0 {
		return fmt.Errorf("%v bytes is not a whole number of blocks", len(data))
	}
	b.blocks = len(data) / blockSize
	b.data = append([]uint8(nil), data...)
	b.tags = make([]uint8, b.blocks*b.tagSize)
	copy(b.tags, tags)
	return nil
}

func (b *blockImage) read(block int, tag []uint8, data []uint8) {
	b.accesses++
	copy(tag, b.tags[block*b.tagSize:(block+1)*b.tagSize])
	copy(data, b.data[block*blockSize:(block+1)*blockSize])
}

func (b *blockImage) write(block int, tag []uint8, data []uint8) {
	b.accesses++
	copy(b.tags[block*b.tagSize:(block+1)*b.tagSize], tag)
	copy(b.data[block*blockSize:(block+1)*blockSize], data)
	b.dirty = true
}

// flush writes the image back to its file if it changed
func (b *blockImage) flush() error {
	if !b.dirty || b.readOnly || b.filename == "" {
		return nil
	}
	out := b.data
	if b.whole {
		out = b.buildWhole()
	} else if b.dc42 {
		out = b.buildDC42()
	}
	if err := os.WriteFile(b.filename, out, 0644); err != nil {
		return err
	}
	b.dirty = false
	return nil
}

func (b *blockImage) buildDC42() []uint8 {
	out := make([]uint8, dc42HeaderSize, dc42HeaderSize+len(b.data)+len(b.tags))
	out[0] = uint8(len(b.name))
	copy(out[1:64], b.name)
	binary.BigEndian.PutUint32(out[64:], uint32(len(b.data)))
	binary.BigEndian.PutUint32(out[68:], uint32(len(b.tags)))
	binary.BigEndian.PutUint32(out[72:], dc42Checksum(b.data))
	tagsChecked := b.tags
	if len(tagsChecked) > b.tagSize {
		tagsChecked = tagsChecked[b.tagSize:]
	}
	binary.BigEndian.PutUint32(out[76:], dc42Checksum(tagsChecked))
	out[80] = b.diskFormat
	out[81] = 0x02
	binary.BigEndian.PutUint16(out[82:], dc42Magic)
	out = append(out, b.data...)
	return append(out, b.tags...)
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
