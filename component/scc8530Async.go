package component

/*
The asynchronous receiver, as the Lisa needs it: its terminal program and its
Xenix take what comes in on a serial port by interrupt, at the baud rate.

Bytes handed to Receive wait on the wire. One comes off it into the chip's
FIFO of three each time a byte's worth of time at the programmed rate has gone
by, while the receiver is on; a byte that finds the FIFO full is lost, and the
overrun is flagged in RR1. The data register gives them up in order. The
register 1 says when the receiver interrupts: on the first character only, on
every character, or never; the interrupt stays up while there is something in
the FIFO, and in the vector of RR2 and the bits of RR3 it comes before the
transmitter of the same channel.

A machine that has not said how fast it runs, which is the tests that do not
care, and a channel in local loopback, which is the boot ROM's self test,
take the bytes off the wire at once.
*/

const (
	// asyncFifoSize is the receive FIFO of the 8530
	asyncFifoSize = 3

	// rr0Cts is the clear to send input, as RR0 reports it
	rr0Cts uint8 = 1 << 5

	// wr15CtsInterrupt enables the interrupt on a clear to send transition
	wr15CtsInterrupt uint8 = 1 << 5

	// wr14BrgFromPclk takes the baud rate generator's clock from PCLK, not
	// from the RTxC pin
	wr14BrgFromPclk uint8 = 1 << 1

	// rr1AsyncOverrun is a byte lost to a full FIFO
	rr1AsyncOverrun uint8 = 1 << 5

	// wr0EnableIntOnNextRx rearms the interrupt on the first character
	wr0EnableIntOnNextRx uint8 = 4 << 3
)

/*
SetClocks gives a channel the clocks its baud rate generator can count down:
the chip's PCLK and the one on its RTxC pin. The register 14 picks between
them. Without it a channel counts down the 3.672MHz of the Macintosh.
*/
func (s *SCC8530) SetClocks(channel int, pclkHz uint64, rtxcHz uint64) {
	c := &s.channels[channel]
	c.pclkHz, c.rtxcHz = pclkHz, rtxcHz
}

/*
SetCts drives the clear to send input of a channel. A transition raises the
external status interrupt, if it is enabled.
*/
func (s *SCC8530) SetCts(channel int, level bool) {
	c := &s.channels[channel]
	if c.cts == level {
		return
	}
	c.cts = level
	if c.write[1]&wr1ExternalInterrupt != 0 && c.write[15]&wr15CtsInterrupt != 0 {
		c.extInterrupt = true
	}
}

// Waiting tells how many bytes are on the wire into a channel, not taken by
// its receiver yet
func (s *SCC8530) Waiting(channel int) int {
	return len(s.channels[channel].rxAsync)
}

// brgClockHz is the clock the baud rate generator counts down
func (c *channel) brgClockHz() uint64 {
	if c.pclkHz == 0 {
		return sccClockHz
	}
	if c.write[14]&wr14BrgFromPclk != 0 || c.rtxcHz == 0 {
		return c.pclkHz
	}
	return c.rtxcHz
}

// receiving tells if the asynchronous receiver is on
func (c *channel) receiving() bool {
	return !c.isSdlc() && c.write[3]&wr3RxEnable != 0
}

// tickAsync takes the bytes off the wire into the FIFO at the baud rate
func (c *channel) tickAsync(cycles uint64) {
	if !c.receiving() || len(c.rxAsync) == 0 {
		c.rxCycles = 0
		return
	}
	byteCycles := c.byteCycles()
	if byteCycles == 0 {
		for len(c.rxAsync) != 0 && len(c.rxFifo) < asyncFifoSize {
			c.takeOffWire()
		}
		return
	}
	if c.rxCycles == 0 {
		// The first byte starts its way in now
		c.rxCycles = byteCycles
	}
	for cycles > 0 && len(c.rxAsync) != 0 {
		if c.rxCycles > cycles {
			c.rxCycles -= cycles
			return
		}
		cycles -= c.rxCycles
		c.takeOffWire()
		c.rxCycles = byteCycles
	}
	if len(c.rxAsync) == 0 {
		c.rxCycles = 0
	}
}

// takeOffWire moves the next byte on the wire into the FIFO, or loses it
// when the FIFO is full
func (c *channel) takeOffWire() {
	value := c.rxAsync[0]
	c.rxAsync = c.rxAsync[1:]
	c.arrive(value)
}

// arrive is a byte received
func (c *channel) arrive(value uint8) {
	if len(c.rxFifo) >= asyncFifoSize {
		c.rxOverrun = true
		return
	}
	if len(c.rxFifo) == 0 && c.write[1]&wr1RxInterruptMask == wr1RxInterruptFirstChar && !c.rxFirstDone {
		c.rxFirst = true
		c.rxFirstDone = true
	}
	c.rxFifo = append(c.rxFifo, value)
}

// readAsync is the data register: the oldest byte of the FIFO
func (c *channel) readAsync() uint8 {
	if !c.receiving() {
		return 0
	}
	if len(c.rxFifo) == 0 && len(c.rxAsync) != 0 && (c.byteCycles() == 0) {
		c.takeOffWire()
	}
	if len(c.rxFifo) == 0 {
		return 0
	}
	value := c.rxFifo[0]
	c.rxFifo = c.rxFifo[1:]
	if len(c.rxFifo) == 0 {
		c.rxFirst = false
	}
	return value
}

// asyncCharAvailable is the receive character available of RR0
func (c *channel) asyncCharAvailable() bool {
	if !c.receiving() {
		return false
	}
	return len(c.rxFifo) != 0 || (len(c.rxAsync) != 0 && c.byteCycles() == 0)
}

// asyncRxInterrupt is the receiver asking for the processor
func (c *channel) asyncRxInterrupt() bool {
	if !c.receiving() || len(c.rxFifo) == 0 {
		return false
	}
	switch c.write[1] & wr1RxInterruptMask {
	case wr1RxInterruptAllChars:
		return true
	case wr1RxInterruptFirstChar:
		return c.rxFirst
	}
	return false
}

// asyncCommand runs the commands of a write to register 0 that belong to the
// asynchronous receiver
func (c *channel) asyncCommand(value uint8) {
	switch value & wr0CommandMask {
	case wr0ErrorReset:
		c.rxOverrun = false
	case wr0EnableIntOnNextRx:
		c.rxFirstDone = false
	}
}
