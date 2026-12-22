package izlisa

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The memory of the Lisa the Office System 3.1 diskettes were made on,
// from the copy on a ProFile installed from them
var testPM = []uint8{
	0x00, 0x04, 0x06, 0x59, 0x71, 0x41, 0x82, 0x23, 0x10, 0x07,
	0x1e, 0xf8, 0x22, 0xae, 0xf8, 0x23, 0x2e, 0xf8, 0x25, 0x20, 0xf8, 0x26,
	0x24, 0xf8, 0x27, 0x10, 0xf8, 0x23, 0x12, 0xf8, 0x23, 0xff,
}

func testPram() [pmSize]uint8 {
	var pm [pmSize]uint8
	for i := range pm {
		pm[i] = 0xff
	}
	copy(pm[:], testPM)
	pm[60], pm[61] = 0, 0
	// The checksum makes the words added and rotated left come to 0
	sum := uint16(0)
	for i := 0; i < pmSize-2; i += 2 {
		sum += binary.BigEndian.Uint16(pm[i:])
		sum = sum<<1 | sum>>15
	}
	binary.BigEndian.PutUint16(pm[62:], -sum)
	return pm
}

func TestPramInfoDevices(t *testing.T) {
	p := &PramInfo{PM: testPram()}
	if !p.Valid() {
		t.Fatal("the memory is not valid")
	}
	if p.StartupDevice() != 7 {
		t.Errorf("starts up from %v, not 7", p.StartupDevice())
	}
	devices, err := p.Devices()
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		name   string
		driver uint32
	}{{"#2", 34}, {"#11", 35}, {"#3", 37}, {"#3#1", 38}, {"#3#3", 39}, {"#2#1", 35}, {"#2#2", 35}}
	if len(devices) != len(want) {
		t.Fatalf("%v devices, not %v", len(devices), len(want))
	}
	for i, w := range want {
		if devices[i].Name() != w.name || devices[i].Driver != w.driver {
			t.Errorf("device %v is %v driver %v, not %v driver %v",
				i, devices[i].Name(), devices[i].Driver, w.name, w.driver)
		}
	}
}

// A long id and extension words, as pack_pm packs them
func TestPramInfoLongDevice(t *testing.T) {
	var p PramInfo
	for i := range p.PM {
		p.PM[i] = 0xff
	}
	// slot 1 stored as 0, chan 2 as 1, long; dev 0 as 31, 1 extension word,
	// the id $1ABCD
	copy(p.PM[pmDevices:], []uint8{0x03, 0xfb, 0xab, 0xcd, 0x12, 0x34})
	devices, err := p.Devices()
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 {
		t.Fatalf("%v devices", len(devices))
	}
	d := devices[0]
	if d.Name() != "#1#2" || d.Driver != 0x1abcd || len(d.Extension) != 1 || d.Extension[0] != 0x1234 {
		t.Errorf("got %+v", d)
	}
}

func TestPramInfoFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "pram.bin")
	data := bytes.Repeat([]uint8{0xff}, pramSize)
	if err := os.WriteFile(filename, data, 0644); err != nil {
		t.Fatal(err)
	}
	p, err := ReadPramInfo(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Blank() || p.Snapshot {
		t.Errorf("blank %v, snapshot %v", p.Blank(), p.Snapshot)
	}

	pm := testPram()
	copy(data[pramSize-pmSize:], pm[:])
	if err := os.WriteFile(filename, data, 0644); err != nil {
		t.Fatal(err)
	}
	if p, err = ReadPramInfo(filename); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	p.Describe(&out)
	for _, want := range []string{"Valid", "slot 2, the upper connector", "2 Port Card (driver 34)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("no %q in:\n%v", want, out.String())
		}
	}
}

// The copy in the volume header, the first block of the volume, of a bare
// diskette image
func TestPramInfoSnapshot(t *testing.T) {
	data := make([]uint8, disketteBytes400K)
	mddf := data[28*blockSize:]
	binary.BigEndian.PutUint16(mddf, 17)
	mddf[mddfVolumeName] = 4
	copy(mddf[mddfVolumeName+1:], "Test")
	binary.BigEndian.PutUint16(mddf[mddfDataSize:], blockSize)
	binary.BigEndian.PutUint16(mddf[mddfSize:], 314)
	binary.BigEndian.PutUint32(mddf[mddfPramID:], 0x7bb26e)
	pm := testPram()
	copy(mddf[mddfPram:], pm[:])
	filename := filepath.Join(t.TempDir(), "disk.dsk")
	if err := os.WriteFile(filename, data, 0644); err != nil {
		t.Fatal(err)
	}
	p, err := ReadPramInfo(filename)
	if err != nil {
		t.Fatal(err)
	}
	if !p.Snapshot || p.MachineID != 0x7bb26e || !p.Valid() || !strings.Contains(p.Where, `"Test", block 28`) {
		t.Errorf("got %+v", p)
	}
	if p.LeftMounted {
		t.Error("left in use")
	}

	// Stopped without shutting down
	mddf[mddfMounted] = 1
	if err := os.WriteFile(filename, data, 0644); err != nil {
		t.Fatal(err)
	}
	if p, err = ReadPramInfo(filename); err != nil || !p.LeftMounted {
		t.Errorf("not left in use, %v", err)
	}

	empty := filepath.Join(t.TempDir(), "empty.dsk")
	if err := os.WriteFile(empty, make([]uint8, disketteBytes400K), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadPramInfo(empty); err == nil {
		t.Error("a diskette with no Lisa file system had a copy")
	}
}

// The header of a tool's file installed on a ProFile, and of the master on
// its diskette
func TestProtectedFiles(t *testing.T) {
	image := newBlockImage(4, disketteTagSize)
	header := func(block int, name string, id uint32, master bool) {
		h := image.data[block*blockSize:]
		h[0] = uint8(len(name))
		copy(h[1:], name)
		h[42] = uint8(block)
		h[hentryType] = userFileType
		binary.BigEndian.PutUint32(h[hentryMachineID:], id)
		h[hentryProtected] = 1
		if master {
			h[hentryMaster] = 1
		}
	}
	header(1, "{T3}obj", 0x7bb26e, false)
	header(3, "{T4}obj", 0, true)
	files := protectedFiles(image)
	want := []ProtectedFile{{"{T3}obj", 0x7bb26e, false}, {"{T4}obj", 0, true}}
	if len(files) != len(want) {
		t.Fatalf("got %+v", files)
	}
	for i := range want {
		if files[i] != want[i] {
			t.Errorf("got %+v, not %+v", files[i], want[i])
		}
	}
}
