package izlisa

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ivanizag/izlisa/component"
)

// sccPort writes a register of a channel of the Lisa's SCC, as the 68000 does
func sccWrite(l *Lisa, channel int, register uint8, value uint8) {
	if register >= 8 {
		l.scc.Write(channel, true, 0x08|(register-8))
	} else if register != 0 {
		l.scc.Write(channel, true, register)
	}
	l.scc.Write(channel, true, value)
}

// asyncSetup puts a channel at 9600 baud, 8 bits, no parity, one stop bit,
// with its receiver and transmitter on, as the Office System's terminal does
func asyncSetup(l *Lisa, channel int) {
	sccWrite(l, channel, 4, 0x44)  // x16, one stop bit
	sccWrite(l, channel, 11, 0x50) // the clocks from the generator
	if channel == component.ChannelA {
		sccWrite(l, channel, 12, 11) // 4MHz / (2 x 16 x 9600) - 2
		sccWrite(l, channel, 14, 0x03)
	} else {
		sccWrite(l, channel, 12, 10) // 3.6864MHz / (2 x 16 x 9600) - 2
		sccWrite(l, channel, 14, 0x01)
	}
	sccWrite(l, channel, 13, 0)
	sccWrite(l, channel, 3, 0xc1)
	sccWrite(l, channel, 5, 0x68)
}

// runCycles runs the chip and the ports for a while, as the machine does
func runCycles(l *Lisa, cycles uint64) {
	for done := uint64(0); done < cycles; done += cyclesPerLine {
		l.scc.Tick(cyclesPerLine)
		l.feedSerialPorts()
	}
}

func TestSerialPortToAFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.bin")
	l := testLisa(t)
	l.config.SerialB = "file:" + path
	if err := l.attachSerialPorts(); err != nil {
		t.Fatal(err)
	}
	asyncSetup(l, component.ChannelB)
	for _, b := range []uint8("Lisa") {
		for l.scc.Read(component.ChannelB, true)&0x04 == 0 {
			runCycles(l, cyclesPerLine)
		}
		l.scc.Write(component.ChannelB, false, b)
	}
	runCycles(l, CPUClockHz/100)
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "Lisa" {
		t.Errorf("the file has %q, want \"Lisa\"", got)
	}
}

func TestSerialPortListens(t *testing.T) {
	l := testLisa(t)
	l.config.SerialA = "listen:127.0.0.1:0"
	if err := l.attachSerialPorts(); err != nil {
		t.Fatal(err)
	}
	defer l.closeSerialPorts()
	asyncSetup(l, component.ChannelA)

	address := l.serialPorts[0].listener.Addr().String()
	conn, err := net.Dial("tcp", address)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	// The carrier comes up once the connection is taken
	deadline := time.Now().Add(2 * time.Second)
	for l.scc.Read(component.ChannelA, true)&0x08 == 0 {
		if time.Now().After(deadline) {
			t.Fatal("no carrier with a connection")
		}
		runCycles(l, cyclesPerLine)
	}

	// From the host to the Lisa, at 9600 baud
	if _, err := conn.Write([]uint8("hi")); err != nil {
		t.Fatal(err)
	}
	got := ""
	deadline = time.Now().Add(2 * time.Second)
	for len(got) < 2 && time.Now().Before(deadline) {
		runCycles(l, cyclesPerLine)
		if l.scc.Read(component.ChannelA, true)&0x01 != 0 {
			got += string(rune(l.scc.Read(component.ChannelA, false)))
		}
	}
	if got != "hi" {
		t.Errorf("the Lisa received %q, want \"hi\"", got)
	}

	// From the Lisa to the host
	l.scc.Write(component.ChannelA, false, 'L')
	runCycles(l, CPUClockHz/100)
	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buffer := make([]uint8, 1)
	if _, err := conn.Read(buffer); err != nil {
		t.Fatal(err)
	}
	if buffer[0] != 'L' {
		t.Errorf("the host received %q, want 'L'", buffer[0])
	}
}

func TestSerialPortSpecIsChecked(t *testing.T) {
	if _, err := openSerialPort("A", component.ChannelA, "modem"); err == nil {
		t.Error("a port with no kind was accepted")
	}
}
