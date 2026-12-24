package izlisa

import (
	"encoding/binary"
	"strings"
)

/*
The name of a disk on the Desktop of the Office System. It is not the name of
the volume, which the Desktop Manager makes "AOS 3.0" on every disk it
initializes (APDM VOL, FormatDisk): it is in the catalog of icons the Desktop
Manager keeps on the disk, the file {!CATALOG}, in the record of the disk
itself (APDM CAT).

The file is found as the OS does. The MDDF has at byte 148 the page of the
list of files, the s-list, at 152 its entries a page and at 154 its pages. An
entry, 14 bytes, has the page of the hints of the file, which start with its
name, the page of its data, and its size. The pages count from the MDDF. On a
diskette they follow each other; on a hard disk they are interleaved, and the
tag of each block has its page. The tag also has the file, and the next page
of it:

	           diskette   hard disk
	the file   4          4, a word
	the page              8, 3 bytes
	the next   8, 11 bits 14, 3 bytes

The file is a B-tree of the Lisa's database library (LIBDB, POOLER). It starts
with $9999, has the size of its pages at byte 20 and the address of the root
at 34. A page ends with 12 bytes: how many records it has, its type, and the
addresses of the pages before and after, -1 if none. Before them, backwards,
a word for each record with its offset in the page. A record of a page that is
not a leaf starts with the address of the page under it.

The records are sorted by the icon they are in, 0 for the Desktop:

	0   the id of the icon it is in
	4   the size of the name, and at 6 its offset in the record
	8   its id, 1 for the disk itself
	12  what it is, objectKinds
	30  when it was created
	38  its size in blocks
	42  the number of its tool
	46  its piece, if it is split over diskettes
*/

const (
	mddfSlist        = 148
	mddfSlistPacking = 152
	mddfSlistPages   = 154
	slistEntrySize   = 14

	catalogFile    = "{!CATALOG}"
	catalogMaxSize = 1 << 20

	dbPageSize  = 20
	dbRoot      = 34
	dbLeaf      = 0x9999
	dbNonLeaf   = 0x9797
	dbPageTail  = 12
	dbNoPage    = 0xffffffff
	catalogDisk = 1
	noPart      = -0x8000
	// catalogRecord is the size of a record without its name
	catalogRecord = 56
	catalogName   = 63
)

// lisaVolume reads the pages of a Lisa volume
type lisaVolume struct {
	image *blockImage
	mddf  int
	// blocks has the block of each page of a hard disk
	blocks map[int]int
}

func newLisaVolume(image *blockImage, mddf int) *lisaVolume {
	v := &lisaVolume{image: image, mddf: mddf}
	if image.tagSize != profileTagSize {
		return v
	}
	v.blocks = make(map[int]int)
	for block := 0; block < image.blocks; block++ {
		tag := v.tag(block)
		// The bit 7 of byte 6 says that the tag is in use
		if binary.BigEndian.Uint16(tag[4:]) == 0 || tag[6]&0x80 == 0 {
			continue
		}
		page := uint24(tag[8:])
		if _, ok := v.blocks[page]; !ok {
			v.blocks[page] = block
		}
	}
	return v
}

func uint24(b []uint8) int {
	return int(b[0])<<16 | int(b[1])<<8 | int(b[2])
}

func (v *lisaVolume) tag(block int) []uint8 {
	return v.image.tags[block*v.image.tagSize : (block+1)*v.image.tagSize]
}

func (v *lisaVolume) block(page int) (int, bool) {
	if v.blocks != nil {
		block, ok := v.blocks[page]
		return block, ok
	}
	block := v.mddf + page
	return block, page >= 0 && block < v.image.blocks
}

// page is the data of a page, nil if it isn't there
func (v *lisaVolume) page(page int) []uint8 {
	block, ok := v.block(page)
	if !ok {
		return nil
	}
	return v.image.data[block*blockSize : (block+1)*blockSize]
}

// lisaFile is a file of the volume, by its entry in the s-list
type lisaFile struct {
	id    uint16
	start int
	size  int
	// header is its hentry, in the first page of its hints
	header []uint8
}

func (f *lisaFile) name() []uint8 {
	return f.header[1 : 1+int(f.header[0])]
}

// files are the files of the volume. The OS's own, the first of the list, have
// no hints.
func (v *lisaVolume) files() []lisaFile {
	mddf := v.image.data[v.mddf*blockSize:]
	slist := int(binary.BigEndian.Uint32(mddf[mddfSlist:]))
	packing := int(binary.BigEndian.Uint16(mddf[mddfSlistPacking:]))
	pages := int(binary.BigEndian.Uint16(mddf[mddfSlistPages:]))
	if packing == 0 || packing*slistEntrySize > blockSize {
		return nil
	}
	var files []lisaFile
	for i := 0; i < pages; i++ {
		entries := v.page(slist + i)
		if entries == nil {
			break
		}
		for j := 0; j < packing; j++ {
			entry := entries[j*slistEntrySize:]
			hints := int(int32(binary.BigEndian.Uint32(entry)))
			if hints <= 0 {
				continue
			}
			h := v.page(hints)
			if h == nil || h[0] == 0 || h[0] > 32 || h[hentryKilled] != 0 {
				continue
			}
			files = append(files, lisaFile{
				id:     uint16(i*packing + j),
				start:  int(binary.BigEndian.Uint32(entry[4:])),
				size:   int(binary.BigEndian.Uint32(entry[8:])),
				header: h,
			})
		}
	}
	return files
}

// file is the data of the file with that name, nil if there is none
func (v *lisaVolume) file(name string, maxSize int) []uint8 {
	for _, f := range v.files() {
		if string(f.name()) == name {
			return v.pagesFrom(f.start, f.id, min(f.size, maxSize))
		}
	}
	return nil
}

// pagesFrom reads a file by the links of its tags
func (v *lisaVolume) pagesFrom(page int, id uint16, size int) []uint8 {
	var data []uint8
	for len(data) < size {
		block, ok := v.block(page)
		if !ok {
			break
		}
		tag := v.tag(block)
		if binary.BigEndian.Uint16(tag[4:]) != id {
			break
		}
		data = append(data, v.image.data[block*blockSize:(block+1)*blockSize]...)
		if v.blocks != nil {
			page = uint24(tag[14:])
		} else {
			page = int(binary.BigEndian.Uint16(tag[8:]) & 0x7ff)
		}
	}
	return data
}

// dbPage is a page of a file of the database
type dbPage []uint8

func dbPageAt(file []uint8, address uint32, size int) dbPage {
	if uint64(address)+uint64(size) > uint64(len(file)) {
		return nil
	}
	return dbPage(file[address : int(address)+size])
}

func (p dbPage) kind() uint16 { return binary.BigEndian.Uint16(p[len(p)-10:]) }
func (p dbPage) next() uint32 { return binary.BigEndian.Uint32(p[len(p)-4:]) }

func (p dbPage) records() int {
	return min(int(binary.BigEndian.Uint16(p[len(p)-dbPageTail:])), (len(p)-dbPageTail)/2)
}

// record is the record i to the end of the page, nil if it has not size bytes
func (p dbPage) record(i int, size int) []uint8 {
	offset := int(binary.BigEndian.Uint16(p[len(p)-dbPageTail-2-2*i:]))
	if offset+size > len(p) {
		return nil
	}
	return p[offset:]
}

// catalogIcon is a record of the catalog
type catalogIcon struct {
	parent, id uint32
	kind       int
	name       string
	created    uint32
	blocks     int
	tool       uint32
	// part is the piece of a document split over diskettes, negative the
	// last, noPart if it is whole
	part int
}

// catalogIcons reads the records of the catalog, in their order, up to the
// first damaged one
func catalogIcons(file []uint8) []catalogIcon {
	if len(file) < blockSize || binary.BigEndian.Uint16(file) != dbLeaf {
		return nil
	}
	size := int(binary.BigEndian.Uint16(file[dbPageSize:]))
	if size < blockSize {
		return nil
	}
	var icons []catalogIcon
	page := dbPageAt(file, binary.BigEndian.Uint32(file[dbRoot:]), size)
	// No more pages than there are, whatever the addresses say
	for left := len(file) / size; page != nil && left > 0; left-- {
		if page.kind() == dbNonLeaf {
			first := page.record(0, 4)
			if first == nil || page.records() == 0 {
				return icons
			}
			page = dbPageAt(file, binary.BigEndian.Uint32(first), size)
			continue
		}
		if page.kind() != dbLeaf {
			return icons
		}
		for i := 0; i < page.records(); i++ {
			r := page.record(i, catalogRecord)
			if r == nil {
				return icons
			}
			length := int(binary.BigEndian.Uint16(r[4:]))
			offset := int(binary.BigEndian.Uint16(r[6:]))
			if length > catalogName || offset+length > len(r) {
				return icons
			}
			icons = append(icons, catalogIcon{
				parent:  binary.BigEndian.Uint32(r),
				id:      binary.BigEndian.Uint32(r[8:]),
				kind:    int(binary.BigEndian.Uint16(r[12:])),
				name:    lisaText(r[offset : offset+length]),
				created: binary.BigEndian.Uint32(r[30:]),
				blocks:  int(binary.BigEndian.Uint32(r[38:])),
				tool:    binary.BigEndian.Uint32(r[42:]),
				part:    int(int16(binary.BigEndian.Uint16(r[46:]))),
			})
		}
		if page.next() == dbNoPage {
			break
		}
		page = dbPageAt(file, page.next(), size)
	}
	return icons
}

// catalogDiskName finds in the catalog the name of the disk, and whether it
// has one
func catalogDiskName(file []uint8) (string, bool) {
	for _, icon := range catalogIcons(file) {
		if icon.parent == 0 && icon.id == catalogDisk {
			return icon.name, true
		}
	}
	return "", false
}

// lisaHighCharacters are the characters of the Lisa from $80 on, those the
// Macintosh took from it
var lisaHighCharacters = []rune("ÄÅÇÉÑÖÜáàâäãåçéèêëíìîïñóòôöõúùûü" +
	"†°¢£§•¶ß®©™´¨≠ÆØ∞±≤≥¥µ∂∑∏π∫ªºΩæø" +
	"¿¡¬√ƒ≈∆«»…\u00a0ÀÃÕŒœ–—“”‘’÷◊ÿ")

func lisaText(text []uint8) string {
	var s strings.Builder
	for _, c := range text {
		switch {
		case c >= ' ' && c < 0x7f:
			s.WriteByte(c)
		case c >= 0x80 && int(c-0x80) < len(lisaHighCharacters):
			s.WriteRune(lisaHighCharacters[c-0x80])
		default:
			s.WriteRune('\ufffd')
		}
	}
	return s.String()
}
