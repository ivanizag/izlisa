package izlisa

import (
	"encoding/binary"
	"errors"
	"testing"
)

const (
	testHeapAt    = 0x4000
	testHeapBase  = 0xee_0000
	testVarsAt    = 0x2000
	testBuffersAt = 0xd000
	testScrapName = "SCRAP1.LOTUS"
)

func testTextPage(text string) []uint8 {
	page := make([]uint8, blockSize)
	copy(page, text)
	binary.BigEndian.PutUint16(page[scrapTextEnd:], uint16(len(text)))
	return page
}

// testClipboard is a memory with SCRAP1, the file number 1, as the current
// copy, with a leader and some pages, the first of them in the heap
func testClipboard(pages int, first string) []uint8 {
	ram := make([]uint8, 0x10000)
	heap := ram[testHeapAt:]
	put := func(at int, value uint32) { binary.BigEndian.PutUint32(heap[at:], value) }
	put(0, testHeapBase+scrapHeapFirst)
	put(scrapHeapObjects, testHeapBase+0x100)
	put(0x100, testHeapBase+0x104)
	put(0x104, testHeapBase+0x200)
	put(0x200, 1<<24|blockSize)
	copy(heap[0x200+scrapObjectData:], testTextPage(first))
	const names = 0x800
	copy(heap[names:], scrapFile1)
	put(names-scrapFileLimit, uint32((pages+1)*blockSize))
	copy(heap[names+2*scrapFileSize:], scrapFile2)
	put(names+2*scrapFileSize-scrapFileLimit, blockSize)

	v := ram[testVarsAt:]
	binary.BigEndian.PutUint16(v[2:], 3)
	binary.BigEndian.PutUint16(v[8:], 1)
	v[10] = 1
	binary.BigEndian.PutUint32(v[12:], testHeapBase)
	v[40] = 1
	return ram
}

// testBuffers fills the buffers of the file system with pages of the file of
// testVolume, in the order given, and is their table
func testBuffers(ram []uint8, pages []uint32, texts []string) []uint8 {
	const tableAt = 0xc000
	for i, page := range pages {
		b := ram[testBuffersAt+i*fileBufferSize:]
		binary.BigEndian.PutUint32(b[4:], 5<<16|blockSize)
		binary.BigEndian.PutUint32(b[8:], 60+page)
		binary.BigEndian.PutUint32(b[12:], page)
		copy(b[fileLabelSize:], testTextPage(texts[i]))
		binary.BigEndian.PutUint32(ram[tableAt+i*fileSlotSize+fileSlotBlock:], 60+page)
	}
	return ram[tableAt:]
}

// testScrapDisk has the file on a ProFile, as testVolume, with the pages told
// by the tags
func testScrapDisk(texts ...string) *blockImage {
	file := make([]uint8, blockSize)
	for _, text := range texts {
		file = append(file, testTextPage(text)...)
	}
	image := testVolume(profileTagSize, 30, testScrapName, file, func(p int) int { return 30 + p })
	mddf := image.data[30*blockSize:]
	binary.BigEndian.PutUint16(mddf, 15)
	binary.BigEndian.PutUint16(mddf[mddfDataSize:], blockSize)
	binary.BigEndian.PutUint16(mddf[mddfSize:], blockSize)
	for i := range len(texts) + 1 {
		binary.BigEndian.PutUint16(image.tags[(30+10+2*i)*profileTagSize+12:], uint16(i))
	}
	return image
}

func TestClipboardText(t *testing.T) {
	check := func(what string, ram []uint8, disks []*blockImage, want string, wantErr error) {
		t.Helper()
		got, err := clipboardText(ram, disks)
		if got != want || !errors.Is(err, wantErr) {
			t.Errorf("%v: %q, %v, want %q, %v", what, got, err, want, wantErr)
		}
	}
	check("nothing", make([]uint8, 0x10000), nil, "", ErrNoClipboard)

	ram := testClipboard(1, "One\rtwo\r")
	check("a page", ram, nil, "One\ntwo", nil)
	ram[testVarsAt+10] = 0
	check("no text", ram, nil, "", ErrNoClipboardText)

	// The disk may be behind the buffers: without them, it isn't trusted
	disks := []*blockImage{testScrapDisk("old", "from the disk, ", "old end")}
	ram = testClipboard(3, "The heap, ")
	check("no disk", ram, nil, "", ErrClipboardIncomplete)
	check("no buffers", ram, disks, "", ErrClipboardIncomplete)

	table := testBuffers(ram, []uint32{8, 3, 7, 6, 9}, []string{"", "new end", "", "", ""})
	check("buffer", ram, disks, "The heap, from the disk, new end", nil)
	copy(table[fileSlotSize+fileSlotBlock:], []uint8{0xff, 0xff, 0xff, 0xff})
	check("buffer not in use", ram, disks, "The heap, from the disk, old end", nil)

	testBuffers(ram, []uint32{8, 3, 3, 6, 9}, []string{"", "one", "another", "", ""})
	check("two buffers", ram, disks, "", ErrClipboardIncomplete)
}
