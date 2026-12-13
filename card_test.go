package izlisa

import (
	"path/filepath"
	"testing"
)

// cardRomForTest is a ROM whose bytes are their own offsets
func cardRomForTest() []uint8 {
	rom := make([]uint8, cardRomSize)
	for i := range rom {
		rom[i] = uint8(i * 7)
	}
	return rom
}

func TestParseSlot(t *testing.T) {
	for _, c := range []struct {
		spec  string
		card  bool
		lower string
		upper string
		bad   bool
	}{
		{"", false, "", "", false},
		{"parallel", true, "", "", false},
		{"parallel,upper=profile:b.dc42", true, "", "profile:b.dc42", false},
		{"parallel,lower=profile:a.dc42,upper=profile:b.dc42", true, "profile:a.dc42", "profile:b.dc42", false},
		{"priam", false, "", "", true},
		{"parallel,middle=profile:a.dc42", false, "", "", true},
		{"parallel,profile:a.dc42", false, "", "", true},
	} {
		card, connectors, err := parseSlot(c.spec)
		if (err != nil) != c.bad {
			t.Errorf("%q: error %v", c.spec, err)
			continue
		}
		if c.bad {
			continue
		}
		if card != c.card || connectors[0] != c.lower || connectors[1] != c.upper {
			t.Errorf("%q: got %v %q %q", c.spec, card, connectors[0], connectors[1])
		}
	}
}

func TestCardAnswersInItsSlot(t *testing.T) {
	l := testLisa(t)
	rom := cardRomForTest()
	l.cards[1] = newParallelCard(l, 1, rom)
	slot2 := uint32(1 * slotSize)

	// The ROM, a byte every two addresses, on the odd ones
	for _, i := range []uint32{0, 1, 2, 100, cardRomSize - 1} {
		if got, _ := l.mm.accessSlot(slot2+2*i+1, false, 0); got != rom[i] {
			t.Errorf("ROM byte %v reads $%02x, want $%02x", i, got, rom[i])
		}
	}

	// The two VIAs, a register every 8 bytes: the data direction register
	// of the port A reads back
	for i, base := range []uint32{cardVia1Base, cardVia2Base} {
		l.mm.accessSlot(slot2+base+1+3*8, true, uint8(0x50+i))
		if got, _ := l.mm.accessSlot(slot2+base+1+3*8, false, 0); got != uint8(0x50+i) {
			t.Errorf("VIA %v: DDRA reads $%02x", i, got)
		}
	}
	if l.cards[1].vias[0].Read(3) != 0x50 || l.cards[1].vias[1].Read(3) != 0x51 {
		t.Error("the writes did not reach the VIA of their connector")
	}

	// The empty slots are a bus error
	if _, ok := l.mm.accessSlot(0x10, false, 0); ok {
		t.Error("the empty slot 1 answered")
	}
}

func TestCardInterruptsAtItsSlotsLevel(t *testing.T) {
	l := testLisa(t)
	for slot, level := range []uint8{5, 4, 3} {
		c := newParallelCard(l, slot, cardRomForTest())
		if got := c.interruptLevel(); got != level {
			t.Errorf("slot %v interrupts at %v, want %v", slot+1, got, level)
		}
	}
	l.cards[0] = newParallelCard(l, 0, cardRomForTest())
	via := l.cards[0].vias[1]
	via.Write(14, 0xc0) // T1 interrupt on
	via.Write(4, 1)
	via.Write(5, 0)
	via.Tick(10)
	if got := l.cardInterrupt(); got != 5 {
		t.Errorf("a timer of the card in slot 1 interrupts at %v, want 5", got)
	}
}

func TestCardConnectorTakesAProfile(t *testing.T) {
	l := testLisa(t)
	l.cards[2] = newParallelCard(l, 2, cardRomForTest())
	port := l.cards[2].ports[cardUpperIndex]
	path := filepath.Join(t.TempDir(), "upper.dc42")
	if err := l.attachParallelDevice(port, "profile:"+path); err != nil {
		t.Fatal(err)
	}
	// OCD low: a drive on the cable; the other connector has none
	if b := port.read(0); b&via2PortBOCD != 0 {
		t.Errorf("port B $%02x: no drive on the upper connector", b)
	}
	if b := l.cards[2].ports[cardLowerIndex].read(0); b&via2PortBOCD == 0 {
		t.Errorf("port B $%02x: a drive on the lower connector", b)
	}
	if err := l.attachParallelDevice(port, "printer"); err == nil {
		t.Error("an unknown device was accepted")
	}
}
