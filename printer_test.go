package izlisa

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa/component"
)

// aStrip is a strip of eight dots in a column, as a driver sends graphics:
// the head at column 10, four columns all black, and the paper fed a page
// and more so that it comes out
var aStrip = append([]uint8("\x1bF0010\x1bG0004\xff\xff\xff\xff"), []uint8("\x1bT99\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n")...)

func pages(t *testing.T, prefix string) []string {
	t.Helper()
	found, err := filepath.Glob(prefix + "_*.png")
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestImageWriterOnASerialPort(t *testing.T) {
	prefix := filepath.Join(t.TempDir(), "page")
	l := testLisa(t)
	l.config.SerialB = "imagewriter:" + prefix
	if err := l.attachSerialPorts(); err != nil {
		t.Fatal(err)
	}
	asyncSetup(l, component.ChannelB)
	for _, b := range aStrip {
		for l.scc.Read(component.ChannelB, true)&0x04 == 0 {
			runCycles(l, cyclesPerLine)
		}
		l.scc.Write(component.ChannelB, false, b)
	}
	runCycles(l, CPUClockHz/100)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if got := pages(t, prefix); len(got) != 1 {
		t.Errorf("%v pages, want 1", got)
	}
}

func TestImageWriterOnAParallelPort(t *testing.T) {
	prefix := filepath.Join(t.TempDir(), "page")
	l := testLisa(t)
	if err := l.attachParallelDevice(l.parallel, "imagewriter:"+prefix); err != nil {
		t.Fatal(err)
	}
	port := l.parallel
	if b := port.read(0); b&via2PortBOCD != 0 || b&via2PortBBusy == 0 {
		t.Errorf("port B $%02x: the printer should be there and ready", b)
	}
	port.write(3, 0xff) // port A out
	port.write(2, 0x1c) // the handshake lines out, ENABLE low
	port.write(0, 0x18)
	port.write(12, 0x01) // CA1 on its rising edge
	for _, b := range aStrip {
		port.write(1, b)
		if l.via2.Read(13)&0x02 == 0 {
			t.Fatalf("no acknowledge on CA1 for $%02x", b)
		}
		port.read(1) // clears it
	}

	// With the port disabled, nothing goes to the printer
	port.write(0, 0x1c)
	port.write(1, 'x')

	if err := l.Flush(); err != nil {
		t.Fatal(err)
	}
	if got := pages(t, prefix); len(got) != 1 {
		t.Errorf("%v pages, want 1", got)
	}
}

func TestPrinterThatPrintsNothingLeavesNothing(t *testing.T) {
	dir := t.TempDir()
	p := newPrinter(filepath.Join(dir, "page"))
	if err := p.close(); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Errorf("%v files left", len(entries))
	}
}
