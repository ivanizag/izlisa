package izlisa

import (
	"fmt"
	"io"
	"os"

	"github.com/ivanizag/izlisa/imagewriter"
)

/*
A printer, an ImageWriter on a serial port or on a parallel one: what the Lisa
sends it comes out as pages, PNG images named after a prefix and their number,
see the imagewriter package, copied from izmac.

The Office System prints on a serial port to the ImageWriter and on a
parallel port to the Apple Dot Matrix Printer, its parallel twin; both take
the same commands. Preferences, Connect Devices, says which printer is on
which port.

On a parallel port, from LisaEm's ADMP: the printer is on the cable (OCD low)
and never busy (BSY high), and takes every byte written to the port A while
the port is enabled (PB2 low), each acknowledged by a pulse on CA1.

Nothing is written until the first byte arrives, so a printer that never
prints leaves nothing behind. A printer that can not write is a printer that
is off: the bytes are dropped and the machine carries on.
*/

const defaultPagePrefix = "izlisa_page"

type printer struct {
	prefix string
	out    io.WriteCloser
	err    error

	// port is the parallel port the printer is on, nil on a serial one
	port      *parallelPort
	ddra, orb uint8
	ddrb      uint8
}

func newPrinter(prefix string) *printer {
	if prefix == "" {
		prefix = defaultPagePrefix
	}
	return &printer{prefix: prefix}
}

// Transmit is a byte for the printer, see component.TransmitSink
func (p *printer) Transmit(value uint8) {
	if p.err != nil {
		return
	}
	if p.out == nil {
		p.load()
	}
	if _, err := p.out.Write([]uint8{value}); err != nil {
		p.err = fmt.Errorf("the printer: %w", err)
		fmt.Fprintln(os.Stderr, p.err)
	}
}

// load puts paper in the printer
func (p *printer) load() *imagewriter.ImageWriter {
	w := imagewriter.New(p.prefix)
	w.OnPage = func(name string) {
		fmt.Printf("The printer has finished a page: %v\n", name)
	}
	p.out = w
	return w
}

// Printing tells if a printer of the serial ports has a page half printed
func (l *Lisa) Printing() bool {
	for _, p := range l.serialPrinters {
		if w, ok := p.out.(*imagewriter.ImageWriter); ok && w.Printing() {
			return true
		}
	}
	return false
}

// close finishes the page being printed
func (p *printer) close() error {
	if p.out == nil {
		return nil
	}
	err := p.out.Close()
	p.out = nil
	return err
}

// On a parallel port, see parallelDevice

func (p *printer) portB(input uint8) uint8 {
	return input &^ via2PortBOCD
}

func (p *printer) viaWrite(reg uint8, value uint8) {
	switch reg {
	case 0:
		p.orb = value
	case 2:
		p.ddrb = value
	case 3:
		p.ddra = value
	case 1, 15:
		enabled := p.ddrb&via2PortBEnable == 0 || p.orb&via2PortBEnable == 0
		if p.ddra != 0 && enabled {
			p.Transmit(value)
			p.port.via.SetCA1(false)
			p.port.via.SetCA1(true)
		}
	}
}

func (p *printer) viaRead(reg uint8, after bool) {}

func (p *printer) tick() {}

func (p *printer) flush() error {
	return p.close()
}
