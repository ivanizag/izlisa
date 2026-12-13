package izlisa

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"

	"github.com/ivanizag/izlisa/component"
)

/*
The two serial ports of the I/O board are the channels of the 8530: port A is
the channel A, the RS-232 one with the full set of modem lines, and port B the
channel B, the RS-422 one a printer or AppleBus would use (Lisa Hardware
Manual, 3.5.1 and 6.4).

The chip's PCLK is the 4MHz of the I/O board, and the channel B's RTxC the
3.6864MHz oscillator the manual says its baud rate is made from. The manual
gives the time constants as TC(A) = 4,000,000/(2 x baud) - 2 and TC(B) =
3,686,400/(2 x baud) - 2, so the channel A counts the PCLK.

What is on the host side of a port is chosen with -serial-a and -serial-b:

	file:PATH       what the Lisa sends is appended to the file, nothing comes in
	tcp:HOST:PORT   a connection to a server, both ways, as to a terminal server
	listen:ADDRESS  a server waiting for one connection at a time, both ways
	imagewriter[:PREFIX]  an ImageWriter, its pages PNG files, see printer.go

A port with something on it raises the carrier detect, the line a terminal
program waits on, and leaves the clear to send down: the Office System's
printer driver takes it up as the printer asking it to wait, and sends
nothing. Bytes from the host wait on the wire
until the receiver of the chip has taken the ones before them, as a cable with
hardware flow control would hold them, and come in at the baud rate.
*/

const (
	sccPclkHz      = 4_000_000
	sccChannelBHz  = 3_686_400
	serialPortA    = component.ChannelA
	serialPortB    = component.ChannelB
	serialReadSize = 512
)

// serialPort is the host side of one of the two ports
type serialPort struct {
	name    string
	channel int

	writer io.Writer
	closer io.Closer

	mutex    sync.Mutex
	incoming []uint8
	conn     net.Conn
	listener net.Listener
}

// configureSerialClocks gives the chip the clocks of the I/O board
func configureSerialClocks(scc *component.SCC8530) {
	scc.SetClocks(serialPortA, sccPclkHz, 0)
	scc.SetClocks(serialPortB, sccPclkHz, sccChannelBHz)
}

// openSerialPort opens what a -serial-a or -serial-b option names
func openSerialPort(name string, channel int, spec string) (*serialPort, error) {
	p := &serialPort{name: name, channel: channel}
	kind, target, _ := strings.Cut(spec, ":")
	switch kind {
	case "file":
		f, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return nil, err
		}
		p.writer, p.closer = f, f
	case "tcp":
		conn, err := net.Dial("tcp", target)
		if err != nil {
			return nil, err
		}
		p.connected(conn)
	case "listen":
		listener, err := net.Listen("tcp", target)
		if err != nil {
			return nil, err
		}
		p.listener = listener
		go p.accept()
	default:
		return nil, fmt.Errorf("serial port %v: %q is not file:PATH, tcp:HOST:PORT or listen:ADDRESS", name, spec)
	}
	return p, nil
}

// accept takes the connections to a listening port, one at a time
func (p *serialPort) accept() {
	for {
		conn, err := p.listener.Accept()
		if err != nil {
			return
		}
		p.mutex.Lock()
		busy := p.conn != nil
		p.mutex.Unlock()
		if busy {
			conn.Close()
			continue
		}
		p.connected(conn)
	}
}

// connected starts taking what comes in on a connection
func (p *serialPort) connected(conn net.Conn) {
	p.mutex.Lock()
	p.conn = conn
	p.mutex.Unlock()
	go func() {
		buffer := make([]uint8, serialReadSize)
		for {
			n, err := conn.Read(buffer)
			if n > 0 {
				p.mutex.Lock()
				p.incoming = append(p.incoming, buffer[:n]...)
				p.mutex.Unlock()
			}
			if err != nil {
				p.mutex.Lock()
				if p.conn == conn {
					p.conn = nil
				}
				p.mutex.Unlock()
				conn.Close()
				return
			}
		}
	}()
}

// Transmit is a byte the Lisa sends, see component.TransmitSink
func (p *serialPort) Transmit(value uint8) {
	if p.writer != nil {
		p.writer.Write([]uint8{value})
		return
	}
	p.mutex.Lock()
	conn := p.conn
	p.mutex.Unlock()
	if conn != nil {
		conn.Write([]uint8{value})
	}
}

// online tells whether something is on the other end
func (p *serialPort) online() bool {
	if p.writer != nil {
		return true
	}
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return p.conn != nil
}

// feed puts what came from the host on the wire, once the chip has taken
// what was there before
func (p *serialPort) feed(scc *component.SCC8530) {
	scc.SetDcd(p.channel, p.online())
	if scc.Waiting(p.channel) != 0 {
		return
	}
	p.mutex.Lock()
	data := p.incoming
	p.incoming = nil
	p.mutex.Unlock()
	if len(data) != 0 {
		scc.Receive(p.channel, data)
	}
}

// close lets go of the host side
func (p *serialPort) close() error {
	p.mutex.Lock()
	conn, listener := p.conn, p.listener
	p.mutex.Unlock()
	if listener != nil {
		listener.Close()
	}
	if conn != nil {
		conn.Close()
	}
	if p.closer != nil {
		return p.closer.Close()
	}
	return nil
}

// attachSerialPorts opens the ports the configuration names
func (l *Lisa) attachSerialPorts() error {
	for _, port := range []struct {
		name    string
		channel int
		spec    string
	}{
		{"A", serialPortA, l.config.SerialA},
		{"B", serialPortB, l.config.SerialB},
	} {
		if port.spec == "" {
			continue
		}
		if kind, prefix, _ := strings.Cut(port.spec, ":"); kind == "imagewriter" {
			p := newPrinter(prefix)
			l.scc.AttachSink(port.channel, p)
			l.serialPrinters = append(l.serialPrinters, p)
			// An ImageWriter is always ready: DCD up and CTS down,
			// as LisaEm has them for its ImageWriter
			l.scc.SetDcd(port.channel, true)
			l.scc.SetCts(port.channel, false)
			continue
		}
		p, err := openSerialPort(port.name, port.channel, port.spec)
		if err != nil {
			return err
		}
		l.scc.AttachSink(port.channel, p)
		l.serialPorts = append(l.serialPorts, p)
	}
	return nil
}

// feedSerialPorts is the host side of the ports, once a scan line
func (l *Lisa) feedSerialPorts() {
	for _, p := range l.serialPorts {
		p.feed(l.scc)
	}
}

// closeSerialPorts lets go of the host side of the ports
func (l *Lisa) closeSerialPorts() error {
	var first error
	for _, p := range l.serialPorts {
		if err := p.close(); err != nil && first == nil {
			first = err
		}
	}
	for _, p := range l.serialPrinters {
		if err := p.close(); err != nil && first == nil {
			first = err
		}
	}
	l.serialPorts, l.serialPrinters = nil, nil
	return first
}
