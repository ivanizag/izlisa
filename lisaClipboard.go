package izlisa

import (
	"bytes"
	"encoding/binary"
	"errors"
	"maps"
	"strings"
)

/*
The text on the Clipboard of the Office System, read from the memory of the
Lisa while it runs. All of it is from the source of the system, LIBSU: SCRAP,
UNITFILE and UNITFF, and LIBSM UNITHZ.

A tool copies in a format of its own, and makes a text of it for the other
tools, the "universal text", when it is left for another window. The text is
written as a LisaWrite file, on one of two files that take turns, as the copy
before is kept for Undo: SCRAP1.LOTUS and SCRAP2.LOTUS. Their pages are in a
heap in the data segment UTDSeg, and the ones that don't fit there, on the
disk.

The heap starts with a header:

	0   the address of its first block, right after the header
	26  a handle to the table of objects
	30  the last entry of the table

An object is the page of a file: its first byte is the file, the next three
the offset in it, and the data is at 8. The heap also has the table of the open
files, 326 bytes each, with the length 6 bytes before the name. The files are
of pages of 512 bytes. Pages out of the heap go through the buffers of the file
system, that may keep them for long before they get to the disk: the block there
has a page of an older copy meanwhile. A buffer is the page after its label, 24
bytes:

	4   the file, a word
	6   the bytes used, a word
	8   the block, a long
	12  the page of the file, a long
	16  the next and the previous blocks, a long each

The buffers follow each other, 21 of them. The table that tells what they have,
12 bytes for each, is somewhere else, VMSTUFF: the device, a word, the block, a
long, when it was used, a long, and whether it has to be written. A buffer not
in use has -1 as the block there, but still its last label and page.

In the file the first page is the leader, and in the others the text comes
first, and the last 9 bits of byte 502 tell where it ends.

Which file is the current one is in the variables of the library, next to each
other:

	0   SCRAP2: the stream, the figures, the file (a word) and whether it
	    has a text
	6   SCRAP1: the same
	12  the address of the heap
	16  the copy before: its process, which file, and more, 20 bytes
	36  the current copy: its process, and at 40 which file, 1 for SCRAP1
*/

const (
	scrapHeapFirst   = 0x8a
	scrapHeapObjects = 26
	scrapHeapLast    = 30
	scrapHeapMaxSize = 0x20000
	scrapObjectData  = 8

	scrapFile1     = "\x0cSCRAP1.LOTUS"
	scrapFile2     = "\x0cSCRAP2.LOTUS"
	scrapFileSize  = 326
	scrapFileLimit = 6

	scrapVariables = 42
	scrapTextEnd   = 502
	scrapMaxText   = 503

	fileLabelSize  = 24
	fileBufferSize = fileLabelSize + blockSize
	fileSlotSize   = 12
	fileSlotBlock  = 2
	fileMinSlots   = 4
)

var (
	// ErrNoClipboard is for a Lisa that isn't running the Office System
	ErrNoClipboard = errors.New("the Lisa has no Clipboard: the Office System isn't running")
	// ErrNoClipboardText is for a Clipboard with nothing on it, with no
	// text, or with what its tool hasn't made a text of yet
	ErrNoClipboardText = errors.New("no text on the Lisa's Clipboard: after a copy, click on the desktop, as the tools leave the text when their window is left")
	// ErrClipboardIncomplete is for a text with pages that are nowhere
	ErrClipboardIncomplete = errors.New("part of the text on the Lisa's Clipboard can't be found, try again")
)

// ClipboardText is the text on the Clipboard of the Office System
func (l *Lisa) ClipboardText() (string, error) {
	return clipboardText(l.mm.ram[l.mm.ramStart:l.mm.ramEnd], l.hardDisks())
}

// clipboardText looks for the heap and the variables. A segment moved by the
// system can leave a copy behind: if there are several they have to agree.
func clipboardText(ram []uint8, disks []*blockImage) (string, error) {
	var text string
	found, err := false, ErrNoClipboard
	for at := 0; at < len(ram); at += blockSize {
		heap := newScrapHeap(ram[at:])
		if heap == nil {
			continue
		}
		base := binary.BigEndian.AppendUint32(nil, heap.base)
		for i := 0; ; i += 2 {
			n := bytes.Index(ram[i:], base)
			if n < 0 {
				break
			}
			i += n
			if i%2 != 0 {
				i--
				continue
			}
			if i < 12 || i-12+scrapVariables > len(ram) {
				continue
			}
			file, hasText, ok := heap.current(ram[i-12 : i-12+scrapVariables])
			if !ok {
				continue
			}
			if !hasText {
				if !found {
					err = ErrNoClipboardText
				}
				continue
			}
			t, e := heap.text(file, ram, disks)
			if found && t != text {
				return "", ErrClipboardIncomplete
			}
			text, err, found = t, e, true
		}
	}
	return text, err
}

type scrapHeap struct {
	base uint32
	data []uint8
	// files is where the name of SCRAP1.LOTUS is in the table of files
	files int
}

// newScrapHeap is the heap at the start of some memory, nil if it isn't there
func newScrapHeap(ram []uint8) *scrapHeap {
	first := binary.BigEndian.Uint32(ram)
	base := first - scrapHeapFirst
	if first < scrapHeapFirst || base%scrapHeapMaxSize != 0 || base == 0 {
		return nil
	}
	h := &scrapHeap{base: base, data: ram[:min(len(ram), scrapHeapMaxSize)]}
	const second = 2 * scrapFileSize
	for i := 0; ; i++ {
		n := bytes.Index(h.data[i:], []byte(scrapFile1))
		if n < 0 {
			return nil
		}
		i += n
		if i >= scrapFileLimit && i+second < len(h.data) &&
			bytes.HasPrefix(h.data[i+second:], []byte(scrapFile2)) {
			h.files = i
			return h
		}
	}
}

// at is the memory of the heap at an address of the Lisa, nil if outside
func (h *scrapHeap) at(address uint32, size int) []uint8 {
	offset := int64(address) - int64(h.base)
	if offset < 0 || offset+int64(size) > int64(len(h.data)) {
		return nil
	}
	return h.data[offset : offset+int64(size)]
}

func (h *scrapHeap) pointer(address uint32) uint32 {
	b := h.at(address, 4)
	if b == nil {
		return 0
	}
	return binary.BigEndian.Uint32(b)
}

// scrapFile is one of the two files, by its number among the open ones
type scrapFile struct {
	number uint8
	name   string
	size   int
}

// current is the file of the current copy, and whether it has a text, by the
// variables of the library; not ok if they aren't them
func (h *scrapHeap) current(v []uint8) (file scrapFile, hasText bool, ok bool) {
	n2, n1 := binary.BigEndian.Uint16(v[2:]), binary.BigEndian.Uint16(v[8:])
	flags := v[4] <= 1 && v[10] <= 1 && v[40] <= 1
	if !flags || n2 != n1+2 || n2 > 0xff {
		return scrapFile{}, false, false
	}
	at, state := h.files, v[6:]
	file = scrapFile{number: uint8(n1), name: scrapFile1[1:]}
	if v[40] == 0 {
		at, state = at+2*scrapFileSize, v
		file = scrapFile{number: uint8(n2), name: scrapFile2[1:]}
	}
	file.size = int(binary.BigEndian.Uint32(h.data[at-scrapFileLimit:]))
	return file, state[4] == 1 && file.size > blockSize, true
}

// pages are the pages of a file in the heap, by their offset in the file
func (h *scrapHeap) pages(file uint8) map[int][]uint8 {
	table := h.pointer(h.pointer(h.base + scrapHeapObjects))
	last := int(binary.BigEndian.Uint16(h.data[scrapHeapLast:]))
	pages := map[int][]uint8{}
	for i := 0; i <= last; i++ {
		object := h.at(h.pointer(table+uint32(4*i)), scrapObjectData+blockSize)
		if object != nil && object[0] == file {
			pages[uint24(object[1:])] = object[scrapObjectData:]
		}
	}
	return pages
}

func (h *scrapHeap) text(file scrapFile, ram []uint8, disks []*blockImage) (string, error) {
	pages := h.pages(file.number)
	var others map[int][]uint8
	var text strings.Builder
	for offset := blockSize; offset < file.size; offset += blockSize {
		page, ok := pages[offset]
		if !ok {
			if others == nil {
				others = scrapOutOfHeap(file, ram, disks)
			}
			if page = others[offset]; page == nil {
				return "", ErrClipboardIncomplete
			}
		}
		end := int(binary.BigEndian.Uint16(page[scrapTextEnd:]) & 0x1ff)
		if end > scrapMaxText {
			return "", ErrClipboardIncomplete
		}
		text.WriteString(scrapText(page[:end]))
	}
	// The system ends the text with a paragraph of its own
	return strings.TrimSuffix(text.String(), "\n"), nil
}

/*
scrapOutOfHeap are the pages of the file in the buffers of the file system, and
the ones on the hard disk that has it for the rest, by their offset.

While the file is open the list of files of the disk is behind, with no size and
no start for it, but the tags of the blocks have the file, at 4, and the page of
it, at 12. A page in two places that differ, one of them left from before, is
taken out.
*/
func scrapOutOfHeap(file scrapFile, ram []uint8, disks []*blockImage) map[int][]uint8 {
	for _, image := range disks {
		mddf := 0
		for mddf < image.blocks && !isMDDF(image.data[mddf*blockSize:(mddf+1)*blockSize]) {
			mddf++
		}
		if mddf == image.blocks {
			continue
		}
		v := newLisaVolume(image, mddf)
		for _, f := range v.files() {
			if string(f.name()) != file.name {
				continue
			}
			pages := map[int][]uint8{}
			for _, block := range v.blocks {
				tag := v.tag(block)
				if binary.BigEndian.Uint16(tag[4:]) == f.id {
					addPage(pages, int(binary.BigEndian.Uint16(tag[12:])),
						image.data[block*blockSize:(block+1)*blockSize])
				}
			}
			buffers, ok := fileBuffers(ram, f.id)
			if !ok {
				// The disk may be behind them
				return nil
			}
			maps.Copy(pages, buffers)
			return pages
		}
	}
	return nil
}

// fileBuffers are the pages of a file in the buffers of the file system, not ok
// if the buffers aren't found
func fileBuffers(ram []uint8, id uint16) (map[int][]uint8, bool) {
	for i := 0; i+fileBufferSize <= len(ram); i += 2 {
		count := 0
		for isFileBuffer(ram, i+count*fileBufferSize) {
			count++
		}
		if count < fileMinSlots {
			continue
		}
		table := fileSlots(ram, i, count)
		if table == nil {
			continue
		}
		pages := map[int][]uint8{}
		for n := range count {
			b := ram[i+n*fileBufferSize:]
			page := binary.BigEndian.Uint32(b[12:])
			inUse := bytes.Equal(table[n*fileSlotSize+fileSlotBlock:][:4], b[8:12])
			if inUse && binary.BigEndian.Uint16(b[4:]) == id && page <= 0xffff {
				addPage(pages, int(page), b[fileLabelSize:fileBufferSize])
			}
		}
		return pages, true
	}
	return nil, false
}

// fileSlots is the table for some buffers, nil if there is none: it has their
// blocks, but for a few not in use
func fileSlots(ram []uint8, buffers int, count int) []uint8 {
	block := func(n int) []uint8 { return ram[buffers+n*fileBufferSize+8:][:4] }
	for first := range min(count, 3) {
		for i := 0; ; i++ {
			n := bytes.Index(ram[i:], block(first))
			if n < 0 {
				break
			}
			i += n
			start := i - fileSlotBlock - first*fileSlotSize
			if start < 0 || start+count*fileSlotSize > len(ram) {
				continue
			}
			table := ram[start : start+count*fileSlotSize]
			same := 0
			for n := range count {
				if bytes.Equal(table[n*fileSlotSize+fileSlotBlock:][:4], block(n)) {
					same++
				}
			}
			if same > count/2 {
				return table
			}
		}
	}
	return nil
}

// isFileBuffer tells if there may be a buffer at an offset
func isFileBuffer(ram []uint8, at int) bool {
	if at < 0 || at+fileBufferSize > len(ram) {
		return false
	}
	file := binary.BigEndian.Uint16(ram[at+4:])
	used := binary.BigEndian.Uint16(ram[at+6:])
	block := binary.BigEndian.Uint32(ram[at+8:])
	return file != 0 && used == blockSize && block != 0 && block < 1<<24
}

func addPage(pages map[int][]uint8, page int, data []uint8) {
	offset := page * blockSize
	if other, ok := pages[offset]; ok && !bytes.Equal(other, data) {
		data = nil
	}
	pages[offset] = data
}

func scrapText(b []uint8) string {
	var s strings.Builder
	for _, c := range b {
		switch {
		case c == '\r':
			s.WriteByte('\n')
		case c == '\t':
			s.WriteByte('\t')
		case c >= ' ':
			s.WriteString(lisaText([]uint8{c}))
		}
	}
	return s.String()
}
