package izlisa

import (
	"encoding/binary"
	"testing"
)

const testDBPage = 1024

type testRecord struct {
	parent, id uint32
	name       string
}

func testDBTail(page []uint8, kind uint16, count int, next uint32) {
	tail := page[testDBPage-dbPageTail:]
	binary.BigEndian.PutUint16(tail, uint16(count))
	binary.BigEndian.PutUint16(tail[2:], kind)
	binary.BigEndian.PutUint32(tail[4:], dbNoPage)
	binary.BigEndian.PutUint32(tail[8:], next)
}

func testLeaf(page []uint8, next uint32, records ...testRecord) {
	offset := 0
	for i, r := range records {
		b := page[offset:]
		binary.BigEndian.PutUint32(b, r.parent)
		binary.BigEndian.PutUint16(b[4:], uint16(len(r.name)))
		binary.BigEndian.PutUint16(b[6:], catalogRecord)
		binary.BigEndian.PutUint32(b[8:], r.id)
		copy(b[catalogRecord:], r.name)
		binary.BigEndian.PutUint16(page[testDBPage-dbPageTail-2-2*i:], uint16(offset))
		offset += (catalogRecord + len(r.name) + 1) &^ 1
	}
	testDBTail(page, dbLeaf, len(records), next)
}

// testCatalog has a root over two leaves, the disk in the second, and a page
// left from before with another name for it
func testCatalog() []uint8 {
	const root, first, second, old = 512, 512 + testDBPage, 512 + 2*testDBPage, 512 + 3*testDBPage
	file := make([]uint8, 512+4*testDBPage)
	binary.BigEndian.PutUint16(file, dbLeaf)
	binary.BigEndian.PutUint16(file[dbPageSize:], testDBPage)
	binary.BigEndian.PutUint32(file[dbRoot:], root)
	binary.BigEndian.PutUint32(file[root:], first)
	testDBTail(file[root:], dbNonLeaf, 1, dbNoPage)
	testLeaf(file[first:], second, testRecord{0, 3, "Clipboard"})
	testLeaf(file[second:], dbNoPage, testRecord{0, 1, "LisaCalc \xd0 3.0"},
		testRecord{0, 2, "Wastebasket"}, testRecord{1, 20, "A folder"})
	testLeaf(file[old:], dbNoPage, testRecord{0, 1, "Old"})
	return file
}

// testVolume puts a file on a volume whose MDDF is at a block, with the page p
// at the block blockOf(p)
func testVolume(tagSize int, mddf int, name string, file []uint8, blockOf func(int) int) *blockImage {
	const id, slist, hints, start = 5, 2, 7, 10
	image := newBlockImage(800, tagSize)
	page := func(p int, fileID uint16, next int) []uint8 {
		block := blockOf(p)
		tag := image.tags[block*tagSize:]
		binary.BigEndian.PutUint16(tag[4:], fileID)
		if tagSize == profileTagSize {
			tag[6] = 0x82
			tag[9], tag[10] = uint8(p>>8), uint8(p)
			tag[15], tag[16] = uint8(next>>8), uint8(next)
		} else {
			binary.BigEndian.PutUint16(tag[8:], 0x8000|uint16(next))
		}
		return image.data[block*blockSize : (block+1)*blockSize]
	}
	h := page(0, 1, 0)
	binary.BigEndian.PutUint32(h[mddfSlist:], slist)
	binary.BigEndian.PutUint16(h[mddfSlistPacking:], 36)
	binary.BigEndian.PutUint16(h[mddfSlistPages:], 1)
	entry := page(slist, 3, 0)[id*slistEntrySize:]
	binary.BigEndian.PutUint32(entry, hints)
	binary.BigEndian.PutUint32(entry[4:], start)
	binary.BigEndian.PutUint32(entry[8:], uint32(len(file)))
	h = page(hints, 0xfffb, 0)
	h[0] = uint8(len(name))
	copy(h[1:], name)
	// Every other page, to need the links
	for i := 0; i*blockSize < len(file); i++ {
		copy(page(start+2*i, id, start+2*i+2), file[i*blockSize:])
	}
	return image
}

func desktopName(image *blockImage, mddf int) (string, bool) {
	return catalogDiskName(newLisaVolume(image, mddf).file(catalogFile, catalogMaxSize))
}

func TestDesktopName(t *testing.T) {
	const want = "LisaCalc – 3.0"
	diskette := testVolume(disketteTagSize, 28, catalogFile, testCatalog(), func(p int) int { return 28 + p })
	if name, ok := desktopName(diskette, 28); !ok || name != want {
		t.Errorf("on a diskette %q, %v", name, ok)
	}

	// The pages of a ProFile are interleaved, some before the MDDF
	interleaved := func(p int) int { return (p+38)&^15 + (p+38)%16*5%16 }
	profile := testVolume(profileTagSize, interleaved(0), catalogFile, testCatalog(), interleaved)
	if name, ok := desktopName(profile, interleaved(0)); !ok || name != want {
		t.Errorf("on a ProFile %q, %v", name, ok)
	}

	none := testVolume(disketteTagSize, 28, "SYSTEM.LOG", testCatalog(), func(p int) int { return 28 + p })
	if name, ok := desktopName(none, 28); ok {
		t.Errorf("%q with no catalog", name)
	}
}

// A damaged catalog gives no name, and does not stop lisainfo
func TestDesktopNameDamaged(t *testing.T) {
	good := testCatalog()
	for size := 0; size < len(good); size += 64 {
		catalogDiskName(good[:size])
	}
	for i := range good {
		for _, value := range []uint8{0x00, 0x7f, 0xff} {
			file := append([]uint8(nil), good...)
			file[i] = value
			catalogDiskName(file)
		}
	}
	loop := testCatalog()
	binary.BigEndian.PutUint32(loop[512:], 512)
	if name, ok := catalogDiskName(loop); ok {
		t.Errorf("%q from a page over itself", name)
	}
}
