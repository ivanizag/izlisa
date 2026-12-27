package izlisa

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// The VIA registers of the parallel port, as the ROM names them
const (
	testORB2   = 0
	testIRA2   = 1
	testDDRB2  = 2
	testDDRA2  = 3
	testPORTA2 = 15
)

// profileHost plays the ROM's part of the ProFile handshake, through the
// I/O space as the processor sees it
type profileHost struct {
	t *testing.T
	l *Lisa
}

func newProfileHost(t *testing.T, blocks int) *profileHost {
	l := testLisa(t)
	l.profile.image = newBlockImage(blocks, profileTagSize)
	l.parallel.update()
	p := &profileHost{t, l}
	// PROINIT: dir=in, cmd=false, enable=true; bits 2, 3 and 4 out
	p.write(testDDRA2, 0)
	p.write(testORB2, 0x18)
	p.write(testDDRB2, 0x1c)
	return p
}

func (p *profileHost) write(reg uint8, value uint8) {
	p.l.mm.accessIO(ioVia2Base+uint32(reg)<<3, true, value)
}

func (p *profileHost) read(reg uint8) uint8 {
	return p.l.mm.accessIO(ioVia2Base+uint32(reg)<<3, false, 0)
}

func (p *profileHost) portB() uint8 {
	return p.read(testORB2)
}

func (p *profileHost) setORB(clear uint8, set uint8) {
	p.write(testORB2, p.l.via2.GetPortB()&^clear|set)
}

// waitNotBusy lets the time pass until BSY rises
func (p *profileHost) waitNotBusy() {
	p.t.Helper()
	for range 1000 {
		if p.portB()&via2PortBBusy != 0 {
			return
		}
		p.l.cycles += cyclesPerLine
		p.l.nextLine()
	}
	p.t.Fatal("the ProFile stays busy")
}

// handshake is FINDD2: lower CMD, check the reply, answer $55 and wait
func (p *profileHost) handshake(expected uint8) {
	p.t.Helper()
	p.setORB(0x10, 0)
	if p.portB()&via2PortBBusy != 0 {
		p.t.Fatal("the ProFile does not go busy on CMD")
	}
	if reply := p.read(testPORTA2); reply != expected {
		p.t.Fatalf("the ProFile replies $%02x, not $%02x", reply, expected)
	}
	p.setORB(0x18, 0) // dir=out, cmd=true
	p.write(testDDRA2, 0xff)
	p.write(testPORTA2, profileAck)
	p.setORB(0, 0x10) // cmd=false
	p.write(testDDRA2, 0)
	p.setORB(0, 0x08)
	p.waitNotBusy()
}

func (p *profileHost) send(data ...uint8) {
	p.setORB(0x08, 0)
	p.write(testDDRA2, 0xff)
	for _, b := range data {
		p.write(testIRA2, b)
	}
	p.setORB(0, 0x08)
	p.write(testDDRA2, 0)
}

func (p *profileHost) receive(n int) []uint8 {
	out := make([]uint8, n)
	for i := range out {
		out[i] = p.read(testIRA2)
	}
	return out
}

func (p *profileHost) command(cmd uint8, block int) {
	p.t.Helper()
	p.handshake(profileReplyReady)
	p.send(cmd, uint8(block>>16), uint8(block>>8), uint8(block), 10, 3)
	p.handshake(cmd + 2)
}

func (p *profileHost) readBlock(block int) (status, tag, data []uint8) {
	p.t.Helper()
	p.command(profileCmdRead, block)
	return p.receive(4), p.receive(profileTagSize), p.receive(blockSize)
}

func TestProfileIsOnTheCable(t *testing.T) {
	l := testLisa(t)
	l.parallel.update()
	if b := l.mm.accessIO(ioVia2Base, false, 0); b&via2PortBOCD == 0 {
		t.Error("OCD is low with no drive")
	}
	p := newProfileHost(t, profileBlocks)
	if b := p.portB(); b&via2PortBOCD != 0 || b&via2PortBBusy == 0 {
		t.Errorf("port B $%02x: the drive should be there and ready", b)
	}
}

func TestProfileReadsABlock(t *testing.T) {
	p := newProfileHost(t, profileBlocks)
	tag := bytes.Repeat([]uint8{0xaa}, profileTagSize)
	data := make([]uint8, blockSize)
	for i := range data {
		data[i] = uint8(i * 7)
	}
	p.l.profile.image.write(1234, tag, data)

	status, gotTag, gotData := p.readBlock(1234)
	if !bytes.Equal(status, []uint8{0, 0, 0, 0}) {
		t.Errorf("status % x", status)
	}
	if !bytes.Equal(gotTag, tag) || !bytes.Equal(gotData, data) {
		t.Errorf("read tag % x... data % x...", gotTag[:4], gotData[:8])
	}

	// And again, from the state the read leaves
	_, _, again := p.readBlock(1234)
	if !bytes.Equal(again, data) {
		t.Error("the second read differs")
	}
}

func TestProfileWritesABlock(t *testing.T) {
	p := newProfileHost(t, profileBlocks)
	tag := bytes.Repeat([]uint8{0x55}, profileTagSize)
	data := bytes.Repeat([]uint8{0x12, 0x34}, blockSize/2)

	p.command(profileCmdWrite, 77)
	p.send(append(append([]uint8(nil), tag...), data...)...)
	p.handshake(profileReplyWrite)
	if status := p.receive(4); !bytes.Equal(status, []uint8{0, 0, 0, 0}) {
		t.Errorf("status % x", status)
	}

	_, gotTag, gotData := p.readBlock(77)
	if !bytes.Equal(gotTag, tag) || !bytes.Equal(gotData, data) {
		t.Error("the block read is not the one written")
	}
	if !p.l.profile.image.dirty {
		t.Error("the image is not marked to be written back")
	}
}

func TestProfileSpareTable(t *testing.T) {
	for _, drive := range []struct {
		blocks int
		name   string
		device uint8
	}{
		{profileBlocks, "PROFILE     \x00", 0x00},
		{profile10Blocks, "PROFILE 10M \x00", 0x10},
	} {
		p := newProfileHost(t, drive.blocks)
		// The table follows the status: it begins where the tag would be
		_, tag, rest := p.readBlock(profileSpareTable)
		data := append(tag, rest...)
		if string(data[:13]) != drive.name {
			t.Errorf("name %q, want %q", data[:13], drive.name)
		}
		if data[13] != 0 || data[14] != 0 || data[15] != drive.device {
			t.Errorf("device % x, want 00 00 %02x", data[13:16], drive.device)
		}
		if blocks := int(data[18])<<16 | int(data[19])<<8 | int(data[20]); blocks != drive.blocks {
			t.Errorf("%v blocks, want %v", blocks, drive.blocks)
		}
		if data[21] != 0x02 || data[22] != 0x14 {
			t.Error("not 532 bytes a block")
		}
	}
}

func TestProfileBlankOf10Mb(t *testing.T) {
	image, err := openProfile(filepath.Join(t.TempDir(), "profile.dc42"), 10)
	if err != nil {
		t.Fatal(err)
	}
	if image.blocks != profile10Blocks {
		t.Errorf("%v blocks", image.blocks)
	}
}

func TestProfileBlockOutOfRange(t *testing.T) {
	p := newProfileHost(t, 100)
	status, _, _ := p.readBlock(100)
	if status[3]&0x40 == 0 {
		t.Errorf("status % x", status)
	}
}

func TestProfileWithoutTheAck(t *testing.T) {
	p := newProfileHost(t, profileBlocks)
	p.setORB(0x10, 0)
	p.setORB(0x18, 0)
	p.write(testDDRA2, 0xff)
	p.write(testPORTA2, 0x00) // not $55
	p.setORB(0, 0x18)
	p.write(testDDRA2, 0)
	if p.l.profile.state != profileIdle {
		t.Error("the drive does not go back to wait")
	}
	p.readBlock(0) // and it still works
}

func TestProfileImageIsMadeAndWrittenBack(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "profile.dc42")
	image, err := openProfile(filename, 5)
	if err != nil {
		t.Fatal(err)
	}
	if image.blocks != profileBlocks {
		t.Fatalf("%v blocks", image.blocks)
	}
	tag := make([]uint8, profileTagSize)
	tag[4] = 0xaa
	image.write(5, tag, bytes.Repeat([]uint8{9}, blockSize))
	if err := image.flush(); err != nil {
		t.Fatal(err)
	}

	again, err := openProfile(filename, 10) // the size of the file stays
	if err != nil {
		t.Fatal(err)
	}
	gotTag := make([]uint8, profileTagSize)
	gotData := make([]uint8, blockSize)
	again.read(5, gotTag, gotData)
	if gotTag[4] != 0xaa || gotData[0] != 9 || !again.dc42 {
		t.Error("the image does not come back as written")
	}
}

// A .image is whole blocks, tag and then data, as Cameo/Aphid and ESProFile
// keep them: 5,175,296 bytes for a 5 MB ProFile
func TestProfileWholeImage(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "profile.image")
	image, err := openProfile(filename, 5)
	if err != nil {
		t.Fatal(err)
	}
	tag := make([]uint8, profileTagSize)
	tag[4] = 0xaa
	image.write(5, tag, bytes.Repeat([]uint8{9}, blockSize))
	if err := image.flush(); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filename)
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) != 5175296 {
		t.Fatalf("%v bytes, not 5175296", len(raw))
	}
	block := raw[5*532 : 6*532]
	if block[4] != 0xaa || block[profileTagSize] != 9 || block[531] != 9 {
		t.Error("block 5 is not its tag and then its data")
	}

	again, err := openProfile(filename, 10)
	if err != nil {
		t.Fatal(err)
	}
	gotTag := make([]uint8, profileTagSize)
	gotData := make([]uint8, blockSize)
	again.read(5, gotTag, gotData)
	if again.blocks != profileBlocks || gotTag[4] != 0xaa || gotData[0] != 9 || !again.whole {
		t.Error("the image does not come back as written")
	}
}

func TestProfileWholeImageOfAnOddSize(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "bad.image")
	if err := os.WriteFile(filename, make([]uint8, 1000), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := openProfile(filename, 5); err == nil {
		t.Error("1000 bytes taken for a ProFile")
	}
}

func TestDiskAccessesCountReadsAndWrites(t *testing.T) {
	p := newProfileHost(t, profileBlocks)
	before := p.l.DiskAccesses()
	p.readBlock(10)
	if got := p.l.DiskAccesses(); got != before+1 {
		t.Errorf("after a read %v accesses, want %v", got, before+1)
	}

	tag := make([]uint8, profileTagSize)
	data := make([]uint8, blockSize)
	p.command(profileCmdWrite, 11)
	p.send(append(tag, data...)...)
	p.handshake(profileReplyWrite)
	p.receive(4)
	if got := p.l.DiskAccesses(); got != before+2 {
		t.Errorf("after a write %v accesses, want %v", got, before+2)
	}
}

func TestAccessesTellTheDisksApart(t *testing.T) {
	p := newProfileHost(t, profileBlocks)
	l := p.l
	l.floppy.insert(blankDiskette(1))
	p.readBlock(10)
	if f, h := l.FloppyAccesses(), l.HardDiskAccesses(); f != 0 || h != 1 {
		t.Errorf("after a read of the ProFile %v and %v accesses, want 0 and 1", f, h)
	}

	l.floppy.shared[fdConfirm] = 0xff
	for i, function := range []uint8{fdFuncRead, fdFuncWrite, fdFuncFormat} {
		if status := l.floppy.executeOnDisk(function); status != 0 {
			t.Fatalf("function %v fails with %v", function, status)
		}
		want := uint64(i + 1)
		if f, h := l.FloppyAccesses(), l.HardDiskAccesses(); f != want || h != 1 {
			t.Errorf("after the function %v %v and %v accesses, want %v and 1", function, f, h, want)
		}
	}
	if got := l.DiskAccesses(); got != 4 {
		t.Errorf("%v accesses in all, want 4", got)
	}

	l.profile.image.filename = "one.dc42"
	if one, other := l.HardDiskAccessesOf("one.dc42"), l.HardDiskAccessesOf("other.dc42"); one != 1 || other != 0 {
		t.Errorf("%v accesses of the ProFile and %v of one that isn't there, want 1 and 0", one, other)
	}

	l.floppy.eject()
	if got := l.FloppyAccesses(); got != 0 {
		t.Errorf("%v accesses with no diskette", got)
	}
}

func TestDiskAccessesWithoutDisks(t *testing.T) {
	l := testLisa(t)
	if got := l.DiskAccesses(); got != 0 {
		t.Errorf("%v accesses with no disk", got)
	}
}
