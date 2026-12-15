package izlisa

import (
	"bytes"
	"testing"
)

func newWidgetHost(t *testing.T) *profileHost {
	p := newProfileHost(t, widgetBlocks)
	p.l.profile.widget = true
	return p
}

// widgetCommand sends a command of the Widget's own, with its check byte,
// and anything that follows it before CMD falls
func (p *profileHost) widgetCommand(reply uint8, command []uint8, follow ...uint8) {
	p.t.Helper()
	sum := uint8(0)
	for _, b := range command {
		sum += b
	}
	p.handshake(profileReplyReady)
	p.send(append(append(command, ^sum), follow...)...)
	p.handshake(reply)
}

func testBlock(seed uint8) ([]uint8, []uint8) {
	tag := bytes.Repeat([]uint8{seed}, profileTagSize)
	data := make([]uint8, blockSize)
	for i := range data {
		data[i] = uint8(i) + seed
	}
	return tag, data
}

func TestWidgetIdentity(t *testing.T) {
	p := newWidgetHost(t)
	p.widgetCommand(0x02, []uint8{0x12, widgetReadID})
	status := p.receive(profileStatusSize)
	id := p.receive(0x24)
	if !bytes.Equal(status, []uint8{0, 0, 0, 0}) {
		t.Errorf("status % x", status)
	}
	if string(id[:13]) != "Widget-10    " {
		t.Errorf("name %q", id[:13])
	}
	if !bytes.Equal(id[13:16], []uint8{0x00, 0x01, 0x00}) {
		t.Errorf("device % x", id[13:16])
	}
	if !bytes.Equal(id[18:21], []uint8{0x00, 0x4c, 0x00}) {
		t.Errorf("capacity % x", id[18:21])
	}
	if id[0x19] != 2 || id[0x1a] != 19 {
		t.Errorf("%v heads, %v sectors", id[0x19], id[0x1a])
	}

	// The ProFile read of $FFFFFF is the same block
	_, tag, _ := p.readBlock(profileSpareTable)
	if string(tag[:13]) != "Widget-10    " {
		t.Errorf("the block $FFFFFF starts %q", tag[:13])
	}
}

func TestWidgetStatus(t *testing.T) {
	p := newWidgetHost(t)
	p.widgetCommand(0x03, []uint8{0x13, widgetReadStatus, 5})
	if got := p.receive(profileStatusSize); !bytes.Equal(got, []uint8{0, 0, 0x03, 0xe0}) {
		t.Errorf("state registers % x", got)
	}
	// Then the drive waits for a command
	p.handshake(profileReplyReady)
}

func TestWidgetSystemRead(t *testing.T) {
	p := newWidgetHost(t)
	for i := range 3 {
		tag, data := testBlock(uint8(i + 1))
		p.l.profile.image.write(100+i, tag, data)
	}
	p.widgetCommand(widgetReplySysRead, []uint8{0x26, widgetSysRead, 3, 0, 0, 100})
	for i := range 3 {
		if i > 0 {
			p.handshake(widgetReplySysRead)
		}
		status := p.receive(profileStatusSize)
		tag, data := testBlock(uint8(i + 1))
		if got := p.receive(profileTagSize); !bytes.Equal(got, tag) || !bytes.Equal(status, []uint8{0, 0, 0, 0}) {
			t.Errorf("block %v: status % x, tag % x", i, status, got[:4])
		}
		if got := p.receive(blockSize); !bytes.Equal(got, data) {
			t.Errorf("block %v: wrong data", i)
		}
	}
	p.handshake(profileReplyReady)
}

func TestWidgetSystemWrite(t *testing.T) {
	p := newWidgetHost(t)
	tag, data := testBlock(1)
	// The first block goes right after the command
	p.widgetCommand(widgetReplySysWrite, []uint8{0x26, widgetSysWrite, 3, 0, 1, 0},
		append(tag, data...)...)
	for i := 1; i < 3; i++ {
		tag, data := testBlock(uint8(i + 1))
		p.send(append(tag, data...)...)
		p.handshake(widgetReplySysWrite)
	}
	p.handshake(widgetReplyWriteEnd)
	if status := p.receive(profileStatusSize); !bytes.Equal(status, []uint8{0, 0, 0, 0}) {
		t.Errorf("status % x", status)
	}
	p.handshake(profileReplyReady)

	for i := range 3 {
		wantTag, wantData := testBlock(uint8(i + 1))
		tag := make([]uint8, profileTagSize)
		data := make([]uint8, blockSize)
		p.l.profile.image.read(0x100+i, tag, data)
		if !bytes.Equal(tag, wantTag) || !bytes.Equal(data, wantData) {
			t.Errorf("block $%x was not written", 0x100+i)
		}
	}
}

func TestWidgetSpareTable(t *testing.T) {
	p := newWidgetHost(t)
	p.widgetCommand(0x0f, []uint8{0x12, widgetReadSpareTable})
	p.receive(profileStatusSize)
	table := p.receive(profileTagSize + blockSize)
	password := []uint8{0xf0, 0x78, 0x3c, 0x1e}
	if !bytes.Equal(table[0:4], password) || !bytes.Equal(table[475:479], password) {
		t.Errorf("passwords % x and % x", table[0:4], table[475:479])
	}
	sum := 0
	for _, b := range table[:473] {
		sum += int(b)
	}
	if got := int(table[473])<<8 | int(table[474]); got != sum&0xffff {
		t.Errorf("checksum $%04x, not $%04x", got, sum)
	}
	// The two copies of the table, in the spares 25 and 50, heading the
	// segments 6 and 12
	if table[10+6] != 25 || table[10+12] != 50 || table[10] != 0x80 {
		t.Errorf("segment heads $%02x $%02x $%02x", table[10], table[16], table[22])
	}
	if table[150+4*25] != 0xf8 || table[150+4*25+2] != 0x55 || table[150+4*50+2] != 0xaa {
		t.Errorf("spares % x and % x", table[150+4*25:154+4*25], table[150+4*50:154+4*50])
	}
}

func TestWidgetModel(t *testing.T) {
	config := NewConfiguration()
	config.Model = Model210
	l := newLisa(config, make([]uint8, romSize))
	if !l.profile.widget || l.floppy.shared[fdRomVer] != romVersionLisa210 || l.viaDivider != viaCycleDividerFast {
		t.Errorf("not a 2/10: widget %v, floppy ROM $%02x, VIA divider %v",
			l.profile.widget, l.floppy.shared[fdRomVer], l.viaDivider)
	}

	config.Profile = "profile.dc42"
	if err := config.Validate(); err != nil {
		t.Fatal(err)
	}
	if config.Profile != "" || config.Slots[0] != "parallel,lower=profile:profile.dc42" {
		t.Errorf("the ProFile of a 2/10 is not put on a card: %q, slot 1 %q", config.Profile, config.Slots[0])
	}
	config = NewConfiguration()
	config.Model = Model25
	config.Widget = "widget.dc42"
	if err := config.Validate(); err == nil {
		t.Error("a 2/5 takes a Widget")
	}
}
