package izlisa

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestDiskList(t *testing.T) {
	type entry struct {
		testRecord
		kind, tool, blocks int
		part               int16
	}
	entries := []entry{
		{testRecord{0, 1, "Disk"}, 25, 0, 0, noPart},
		{testRecord{1, 106, "LisaCalc"}, kindTool, 3, 99, noPart},
		{testRecord{1, 108, "A folder"}, kindFolder, 0, 9, noPart},
		{testRecord{1, 112, "Long"}, kindDocument, 1, 361, -2},
		{testRecord{108, 109, "A sheet"}, kindDocument, 3, 9, noPart},
		// In each other, so in nothing
		{testRecord{201, 200, "Lost"}, kindFolder, 0, 0, noPart},
		{testRecord{200, 201, ""}, kindFolder, 0, 0, noPart},
	}
	file := make([]uint8, 512+testDBPage)
	binary.BigEndian.PutUint16(file, dbLeaf)
	binary.BigEndian.PutUint16(file[dbPageSize:], testDBPage)
	binary.BigEndian.PutUint32(file[dbRoot:], 512)
	page := file[512:]
	var records []testRecord
	for _, e := range entries {
		records = append(records, e.testRecord)
	}
	testLeaf(page, dbNoPage, records...)
	for i, e := range entries {
		r := dbPage(page).record(i, catalogRecord)
		binary.BigEndian.PutUint16(r[12:], uint16(e.kind))
		binary.BigEndian.PutUint32(r[30:], 0x80000000)
		binary.BigEndian.PutUint32(r[38:], uint32(e.blocks))
		binary.BigEndian.PutUint32(r[42:], uint32(e.tool))
		binary.BigEndian.PutUint16(r[46:], uint16(e.part))
	}
	image := testVolume(disketteTagSize, 28, catalogFile, file, func(p int) int { return 28 + p })
	info := &PramInfo{volume: newLisaVolume(image, 28)}
	var out strings.Builder
	info.List(&out)
	for _, want := range []string{
		"\n    Disk ", "\n      LisaCalc ", "tool 3\n",
		"\n      A folder ", "\n        A sheet ", "LisaCalc document\n",
		"LisaWrite document, part 2, the last\n",
		"\n    Lost ", "\n      (no name) ",
		"System files, how the Lisa stores it: 1.", "Belongs to\n", "{!CATALOG}  ",
	} {
		if strings.Count(out.String(), want) != 1 {
			t.Errorf("not one %q in:\n%v", want, out.String())
		}
	}

	icons := newDiskIcons(catalogIcons(file))
	for name, want := range map[string]string{
		"{T3}obj": "LisaCalc", "{T8}obj": "LisaProject", "{T6800}icon": "tool 6800",
		"{D109T3}": "A sheet", "{F108}": "A folder", "{F999}": "",
		"{!CATALOG}": "", "system.os": "", "{}": "", "{T99999999999}": "",
	} {
		if got := icons.owner(name); got != want {
			t.Errorf("%v is of %q, not %q", name, got, want)
		}
	}
}

func TestLisaDate(t *testing.T) {
	for seconds, want := range map[uint32]string{
		0: "", 0x80000000: "", 1: "1901-01-01 00:00", 86400 * 365: "1902-01-01 00:00",
	} {
		if got := lisaDate(seconds); got != want {
			t.Errorf("%v is %q, not %q", seconds, got, want)
		}
	}
}
