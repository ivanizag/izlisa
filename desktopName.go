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
*/

const (
	mddfSlist        = 148
	mddfSlistPacking = 152
	mddfSlistPages   = 154
	slistEntrySize   = 14

	catalogFile    = "{!CATALOG}"
	catalogMaxSize = 1 << 20

	dbPageSize   = 20
	dbRoot       = 34
	dbLeaf       = 0x9999
	dbNonLeaf    = 0x9797
	dbPageTail   = 12
	dbNoPage     = 0xffffffff
	catalogIDPos = 8
	catalogDisk  = 1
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

// file is the data of the file with that name, nil if there is none
func (v *lisaVolume) file(name string, maxSize int) []uint8 {
	mddf := v.image.data[v.mddf*blockSize:]
	slist := int(binary.BigEndian.Uint32(mddf[mddfSlist:]))
	packing := int(binary.BigEndian.Uint16(mddf[mddfSlistPacking:]))
	pages := int(binary.BigEndian.Uint16(mddf[mddfSlistPages:]))
	if packing == 0 || packing*slistEntrySize > blockSize {
		return nil
	}
	for i := 0; i < pages; i++ {
		entries := v.page(slist + i)
		if entries == nil {
			return nil
		}
		for j := 0; j < packing; j++ {
			entry := entries[j*slistEntrySize:]
			hints := int(int32(binary.BigEndian.Uint32(entry)))
			if hints <= 0 {
				continue
			}
			h := v.page(hints)
			if h == nil || int(h[0]) != len(name) || string(h[1:1+len(name)]) != name ||
				h[hentryKilled] != 0 {
				continue
			}
			size := int(binary.BigEndian.Uint32(entry[8:]))
			return v.pagesFrom(int(binary.BigEndian.Uint32(entry[4:])),
				uint16(i*packing+j), min(size, maxSize))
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

// catalogDiskName finds in the catalog the name of the disk. It is among the
// first records, the icons on the Desktop.
func catalogDiskName(file []uint8) (string, bool) {
	if len(file) < blockSize || binary.BigEndian.Uint16(file) != dbLeaf {
		return "", false
	}
	size := int(binary.BigEndian.Uint16(file[dbPageSize:]))
	if size < blockSize {
		return "", false
	}
	page := dbPageAt(file, binary.BigEndian.Uint32(file[dbRoot:]), size)
	// No more pages than there are, whatever the addresses say
	for left := len(file) / size; page != nil && left > 0; left-- {
		if page.kind() == dbNonLeaf {
			first := page.record(0, 4)
			if first == nil || page.records() == 0 {
				return "", false
			}
			page = dbPageAt(file, binary.BigEndian.Uint32(first), size)
			continue
		}
		if page.kind() != dbLeaf {
			return "", false
		}
		for i := 0; i < page.records(); i++ {
			r := page.record(i, catalogRecord)
			if r == nil || binary.BigEndian.Uint32(r) != 0 {
				return "", false
			}
			if binary.BigEndian.Uint32(r[catalogIDPos:]) != catalogDisk {
				continue
			}
			length := int(binary.BigEndian.Uint16(r[4:]))
			offset := int(binary.BigEndian.Uint16(r[6:]))
			if length > catalogName || offset+length > len(r) {
				return "", false
			}
			return lisaText(r[offset : offset+length]), true
		}
		if page.next() == dbNoPage {
			break
		}
		page = dbPageAt(file, page.next(), size)
	}
	return "", false
}

// desktopName is the name of the disk on the Desktop, and whether it has one
func desktopName(image *blockImage, mddf int) (string, bool) {
	return catalogDiskName(newLisaVolume(image, mddf).file(catalogFile, catalogMaxSize))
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
