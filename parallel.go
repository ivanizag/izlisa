package izlisa

import "github.com/ivanizag/izlisa/component"

/*
A parallel port is a 6522 VIA and what is on its cable. The Lisa has one on
the I/O board, the VIA at $FCD901, and the 2-port card two more per slot.
They all speak to a drive the same way, see profile.go: the data on the port
A, the handshake on the port B, BSY on CA1 too.

The port B of the built-in port also carries DSKDIAG, the floppy controller
being ready, and its drive is reset by the bit 7 of the port B of the
keyboard VIA. The ports of the card have neither.
*/

// parallelDevice is what can be on the cable of a parallel port
type parallelDevice interface {
	// portB is the device's lines on the inputs of the port B
	portB(input uint8) uint8
	// viaWrite follows what the processor writes to the VIA
	viaWrite(reg uint8, value uint8)
	// viaRead is called before and after the processor reads the VIA
	viaRead(reg uint8, after bool)
	// tick is the device's time going by, once a scan line
	tick()
	// flush writes back what the device keeps in a file
	flush() error
}

type parallelPort struct {
	lisa *Lisa
	via  *component.MOS6522

	// device is what is on the cable, nil for nothing
	device parallelDevice

	// otherInputs puts the lines of the port B that are not the cable's,
	// resetLine tells if the drive is held in reset; both nil on the card
	otherInputs func(input uint8) uint8
	resetLine   func() bool
}

func newParallelPort(l *Lisa, via *component.MOS6522) *parallelPort {
	return &parallelPort{lisa: l, via: via}
}

// update drives the inputs of the port B and CA1
func (pp *parallelPort) update() {
	input := uint8(0xff)
	if pp.otherInputs != nil {
		input = pp.otherInputs(input)
	}
	if pp.device != nil {
		input = pp.device.portB(input)
	}
	pp.via.SetInputB(input)
	pp.via.SetCA1(input&via2PortBBusy != 0)
}

// write is the processor writing a register of the VIA
func (pp *parallelPort) write(reg uint8, value uint8) {
	pp.via.Write(reg, value)
	if pp.device != nil {
		pp.device.viaWrite(reg, value)
	}
}

// read is the processor reading a register of the VIA
func (pp *parallelPort) read(reg uint8) uint8 {
	if pp.device != nil {
		pp.device.viaRead(reg, false)
	}
	value := pp.via.Read(reg)
	if pp.device != nil {
		pp.device.viaRead(reg, true)
	}
	return value
}

// tick lets the time go by for the device, once a scan line
func (pp *parallelPort) tick() {
	if pp.device != nil {
		pp.device.tick()
	}
	pp.update()
}

// resetAsserted tells if the drive on the port is held in reset
func (pp *parallelPort) resetAsserted() bool {
	return pp.resetLine != nil && pp.resetLine()
}

func (pp *parallelPort) flush() error {
	if pp.device == nil {
		return nil
	}
	return pp.device.flush()
}
