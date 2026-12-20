package izlisa

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ivanizag/izlisa/component"
)

/*
The 2-port parallel card, Apple's card with two more ProFile connectors, in
any of the three expansion slots. Each slot is 16Kb of the I/O space, at
$FC0000, $FC4000 and $FC8000, of which the card answers on the odd bytes:

	$0000-$1FFF  its ROM, 341-0193-A, a byte every 2 addresses
	$2000-$27FF  the VIA of the lower connector, a register every 8 bytes
	$2800-$2FFF  the VIA of the upper connector

The boot ROM reads the ROM with MOVEP: a word of id, $E002, bootable and with
a status routine; a word count; the program, loaded at $20000, and a
checksum. It calls the status routine at $20000, which tests both VIAs and
times the timers of the upper one with its interrupt, and boots through the
entry at $20002, the boot device id saying the connector: 3 and 4 for the
lower and upper connectors of slot 1, 6 and 7 of slot 2, 9 and 10 of slot 3.
The card's program works out the interrupt level from the slot's address:
5, 4 and 3 for the slots 1, 2 and 3.

Each connector is a parallel port as the built-in one, without its DSKDIAG
and its reset line, see parallel.go. The VIAs are ticked by the E clock as
the ones of the I/O board.
*/

const (
	slotSize       = 0x4000
	slotCount      = 3
	cardRomSize    = 2048
	cardVia1Base   = 0x2000
	cardVia2Base   = 0x2800
	cardViaEnd     = 0x3000
	cardUnmapped   = 0xff
	cardRomName    = "341-0193-A.BIN"
	cardRomSha1    = "9e7f7dc042c9082662ef31c1900920e40a0894dd"
	cardLowerIndex = 0
	cardUpperIndex = 1

	// DefaultCardRomFile is where the ROM of the 2-port card is kept
	DefaultCardRomFile = "lisa_2port_card_341-0193-A.bin"
)

// The connectors of the card, by their names in Preferences
var cardConnectorNames = [2]string{"lower", "upper"}

type parallelCard struct {
	slot  int // 0 to 2
	rom   []uint8
	ports [2]*parallelPort
	vias  [2]*component.MOS6522
}

func newParallelCard(l *Lisa, slot int, rom []uint8) *parallelCard {
	c := &parallelCard{slot: slot, rom: rom}
	for i := range c.ports {
		c.vias[i] = &component.MOS6522{}
		c.ports[i] = newParallelPort(l, c.vias[i])
		c.ports[i].update()
	}
	return c
}

// interruptLevel is the level of the slot's interrupt
func (c *parallelCard) interruptLevel() uint8 {
	return uint8(5 - c.slot)
}

// isVia tells if an offset in the slot is one of the card's VIAs
func (c *parallelCard) isVia(offset uint32) bool {
	return offset >= cardVia1Base && offset < cardViaEnd
}

// access is the processor reaching an offset in the slot
func (c *parallelCard) access(offset uint32, write bool, value uint8) uint8 {
	if offset&1 == 0 {
		return cardUnmapped
	}
	switch {
	case offset < cardVia1Base:
		if write {
			return 0
		}
		return c.rom[(offset>>1)&(cardRomSize-1)]
	case c.isVia(offset):
		port := c.ports[(offset-cardVia1Base)/0x800]
		reg := uint8(offset>>3) & 0xf
		if write {
			port.write(reg, value)
			return 0
		}
		return port.read(reg)
	}
	return cardUnmapped
}

func (c *parallelCard) tickVias(ticks uint64) {
	for _, via := range c.vias {
		via.Tick(ticks)
	}
}

func (c *parallelCard) interruptAsserted() bool {
	return c.vias[0].InterruptAsserted() || c.vias[1].InterruptAsserted()
}

func (c *parallelCard) reset() {
	for _, via := range c.vias {
		via.Reset()
	}
}

func (c *parallelCard) tick() {
	for _, port := range c.ports {
		port.tick()
	}
}

func (c *parallelCard) flush() error {
	var first error
	for _, port := range c.ports {
		if err := port.flush(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

/*
parseSlot reads what a -slot option says is in a slot: nothing, or the
2-port card with what is on its connectors:

	parallel
	parallel,lower=profile:FILE,upper=imagewriter:PREFIX
*/
func parseSlot(spec string) (card bool, connectors [2]string, err error) {
	if spec == "" {
		return false, connectors, nil
	}
	parts := strings.Split(spec, ",")
	if parts[0] != "parallel" {
		return false, connectors, fmt.Errorf("the slot has %q: the card known is parallel, the 2-port card", parts[0])
	}
	for _, part := range parts[1:] {
		name, device, ok := strings.Cut(part, "=")
		if !ok {
			return false, connectors, fmt.Errorf("%q is not lower=DEVICE or upper=DEVICE", part)
		}
		index := -1
		for i, n := range cardConnectorNames {
			if n == name {
				index = i
			}
		}
		if index < 0 {
			return false, connectors, fmt.Errorf("the card has a lower and an upper connector, not %q", name)
		}
		connectors[index] = device
	}
	return true, connectors, nil
}

// attachParallelDevice puts what a connector option names on a port
func (l *Lisa) attachParallelDevice(port *parallelPort, spec string) error {
	if spec == "" {
		return nil
	}
	kind, target, _ := strings.Cut(spec, ":")
	switch kind {
	case "profile":
		image, err := openProfile(target, l.config.ProfileMb)
		if err != nil {
			return err
		}
		p := newProfile(port)
		p.image = image
		port.device = p
	case "imagewriter":
		p := newPrinter(target)
		p.port = port
		port.device = p
	default:
		return fmt.Errorf("%q is not profile:FILE or imagewriter[:PREFIX]", spec)
	}
	port.update()
	return nil
}

// insertCards puts the cards the configuration names in their slots
func (l *Lisa) insertCards() error {
	var rom []uint8
	for slot, spec := range l.config.Slots {
		card, connectors, err := parseSlot(spec)
		if err != nil {
			return fmt.Errorf("slot %v: %w", slot+1, err)
		}
		if !card {
			continue
		}
		if rom == nil {
			if rom, err = loadCardRom(l.config.CardRomFile, os.Stdout); err != nil {
				return err
			}
		}
		c := newParallelCard(l, slot, rom)
		for i, device := range connectors {
			if err := l.attachParallelDevice(c.ports[i], device); err != nil {
				return fmt.Errorf("slot %v, %v connector: %w", slot+1, cardConnectorNames[i], err)
			}
		}
		l.cards[slot] = c
		l.hasCards = true
	}
	return nil
}

// loadCardRom reads the ROM of the 2-port card, downloading the default one
// if it is not there
func loadCardRom(filename string, out io.Writer) ([]uint8, error) {
	if _, err := os.Stat(filename); err != nil && filename == DefaultCardRomFile {
		fmt.Fprintf(out, "Downloading the ROM of the 2-port parallel card from bitsavers\n")
		data, err := downloadCardRom()
		if err != nil {
			return nil, err
		}
		if err := os.WriteFile(filename, data, 0o644); err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	if len(data) != cardRomSize {
		return nil, fmt.Errorf("the card ROM %v has %v bytes, the 2-port card's has %v",
			filename, len(data), cardRomSize)
	}
	return data, nil
}

func downloadCardRom() ([]uint8, error) {
	var lastErr error
	for _, mirror := range romMirrors {
		data, err := download(mirror+cardRomName, cardRomSize+1)
		if err != nil {
			lastErr = err
			continue
		}
		digest := sha1.Sum(data)
		if hex.EncodeToString(digest[:]) != cardRomSha1 {
			lastErr = fmt.Errorf("%v from %v is not the expected ROM", cardRomName, mirror)
			continue
		}
		return data, nil
	}
	return nil, fmt.Errorf("can not download the card ROM %v: %w", cardRomName, lastErr)
}
