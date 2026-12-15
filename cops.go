package izlisa

import (
	"time"
)

/*
The keyboard COPS, a COP421 microcontroller on the I/O board that looks after
the keyboard, the mouse, the real time clock and the soft power. It is not
run: what it does is emulated from the protocol the boot ROM speaks with it,
on the VIA at $FCDD81. See the Lisa Hardware Manual, section 2.5.4, and the
boot ROM routines COPSCMD, GETDATA and WT4INPUT.

The VIA lines:

	port A    the data both ways
	CA1       the COPS has put a byte on the port A, on the edge the PCR selects
	PB0       output, low holds the keyboard and the mouse in reset
	PB4       input, FDIR, the floppy controller interrupt
	PB6       input, CRDY, low when the COPS is ready to take a command

A command is sent by putting it on the port A output register, waiting for
CRDY low, turning the port A to output with DDRA=$FF, waiting for CRDY to go
high, which is the COPS taking it, and turning the port back to input.

The commands:

	0000 0000  turn the I/O port on        0011 nnnn  low keyboard LEDs
	0000 0001  turn the I/O port off       0100 nnnn  high keyboard LEDs
	0000 0010  read the clock              0101 nnnn  NMI key, high nibble
	0001 nnnn  write a nibble to the clock 0110 nnnn  NMI key, low nibble
	0010 spmm  clock modes: s set mode,    0111 ennn  mouse: e enables it,
	           p power, mm the timer                  nnn*4ms between reports
	1xxx xxxx  nothing

What comes from it:

	drrr nnnn  a key, d set when it goes down; $86/$06 is the mouse button
	00 dx dy   the mouse moved, signed deltas
	80 xx      a reset code: $00-$DF the keyboard id, $E0-$EF the clock
	           follows (80 Ey dd dh hm ms st), $FB the power switch, $FC the
	           clock timer, $FD the keyboard unplugged, $FE/$FF a COPS failure
	87 / 07    the mouse plugged in / unplugged

After the reset line is released the COPS sends $80 and the keyboard id.
*/

const (
	copsReset    = 0x80
	copsMouse    = 0x00
	copsPowerKey = 0xfb

	// keyboardIdUS is the final US keyboard. The boot ROM masks the top
	// two bits, the manufacturer, and reads $3x as US: $3D is Canadian,
	// $2F British, $2E German, $2D French. TODO: verify the top bits.
	keyboardIdUS = 0xbf

	copsPortBReset = 1 << 0
	copsPortBFDIR  = 1 << 4
	copsPortBCRDY  = 1 << 6

	/*
		copsReadyPeriod is how often the COPS looks at the port for a
		command, in processor cycles, and copsReadyLow how long CRDY is low
		then. The system's command routine waits for CRDY to go high, and
		gives up and starts again if it doesn't go low within some 16
		reads, a loop of 448 cycles. The COPS runs on its own crystal, so
		that the two can't stay in step: the period shares no factor with
		the 4 cycles every instruction takes. TODO: the real period.
	*/
	copsReadyPeriod = 877
	copsReadyLow    = cyclesPerLine

	// copsBusyCycles is how long CRDY stays high after a command is taken
	copsBusyCycles = 100 * CPUClockHz / 1_000_000

	// copsByteGap is the least time between two bytes to the processor
	copsByteGap = 200 * CPUClockHz / 1_000_000

	// copsByteTime is how long a byte stays on the port unread before the
	// next replaces it
	copsByteTime = 2 * CPUClockHz / 1000

	// copsMouseTick is the unit of the mouse report interval, 4ms
	copsMouseTick = 4 * CPUClockHz / 1000
)

type cops struct {
	lisa *Lisa

	// What the processor has written to the VIA, as far as the COPS cares
	ora, ddra uint8
	orb, ddrb uint8
	pcr       uint8

	queue []uint8

	// busyUntil is when CRDY goes low again, nextByteAt when the next byte
	// can be handed over
	busyUntil  uint64
	nextByteAt uint64
	commandIn  bool // the port A has been turned to output and not back yet
	inReset    bool

	keyboardId uint8

	mouseEnabled  bool
	mouseInterval uint64
	nextMouseAt   uint64
	mouseDx       int
	mouseDy       int

	clock copsClock

	// handedOver is set while the byte last handed over, at handedOverAt,
	// is not read
	handedOver   bool
	handedOverAt uint64
	handedByte   uint8

	// poweredOff is set when the system asks the COPS to switch it off
	poweredOff bool
}

func newCops(lisa *Lisa) *cops {
	start := lisa.config.ClockStart
	if start.IsZero() {
		start = time.Now()
	}
	return &cops{
		lisa:       lisa,
		keyboardId: keyboardIdUS,
		clock:      newCopsClock(start),
	}
}

// viaWrite follows the writes to the registers of the VIA that matter
func (c *cops) viaWrite(reg uint8, value uint8) {
	switch reg {
	case 0:
		c.orb = value
	case 1, 15:
		c.ora = value
	case 2:
		c.ddrb = value
	case 3:
		c.ddra = value
	case 12:
		c.pcr = value
	}
	c.update()
}

// viaReset follows the VIA being reset: every line an input again
func (c *cops) viaReset() {
	c.ora, c.ddra, c.orb, c.ddrb, c.pcr = 0, 0, 0, 0, 0
	c.update()
}

// update reacts to the lines the processor drives
func (c *cops) update() {
	resetLine := c.ddrb&copsPortBReset != 0 && c.orb&copsPortBReset == 0
	if resetLine && !c.inReset {
		c.inReset = true
		c.queue = c.queue[:0]
		c.handedOver = false
	} else if !resetLine && c.inReset {
		c.inReset = false
		c.queue = append(c.queue, copsReset, c.keyboardId)
	}

	if c.ddra != 0 && !c.commandIn {
		c.commandIn = true
		if c.lisa.cycles >= c.busyUntil {
			c.busyUntil = c.lisa.cycles + copsBusyCycles
			c.command(c.ora)
		}
	} else if c.ddra == 0 {
		c.commandIn = false
	}
}

func (c *cops) command(cmd uint8) {
	switch {
	case cmd == 0x02:
		c.queue = append(c.queue, c.clock.read(c.lisa.cycles)...)
	case cmd&0xf0 == 0x10:
		c.clock.nibble(cmd)
	case cmd&0xf0 == 0x20:
		// The p bit clear powers the system off
		if cmd&0x04 == 0 {
			c.poweredOff = true
		}
		c.clock.modes(cmd, c.lisa.cycles)
	case cmd&0xf0 == 0x70:
		c.mouseEnabled = cmd&0x08 != 0
		c.mouseInterval = uint64(cmd&0x07) * copsMouseTick
		if c.mouseInterval == 0 {
			c.mouseInterval = copsMouseTick
		}
	}
	// TODO: the NMI key
}

// updatePortB sets the lines of the port B the COPS and the floppy
// controller drive. It runs on every read of the port, as CRDY moves faster
// than the scan lines.
func (c *cops) updatePortB() {
	now := c.lisa.cycles
	input := uint8(0xff) &^ copsPortBFDIR
	if c.lisa.floppy.interruptAsserted() {
		input |= copsPortBFDIR
	}
	ready := now >= c.busyUntil && now%copsReadyPeriod < copsReadyLow
	if ready {
		input &^= copsPortBCRDY
	} else {
		input |= copsPortBCRDY
	}
	c.lisa.via1.SetInputB(input)
}

// tick hands the queued bytes over and keeps CRDY and the mouse going
func (c *cops) tick() {
	now := c.lisa.cycles
	via := c.lisa.via1

	c.updatePortB()

	if c.clock.timerRanOut(now) {
		c.queue = append(c.queue, copsReset, copsTimer)
	}

	if c.mouseEnabled && now >= c.nextMouseAt {
		c.nextMouseAt = now + c.mouseInterval
		c.reportMouse()
	}

	/*
		A byte is handed over when the last one has been read, reading the
		port A clears the CA1 flag, and a gap after: a program that reads the
		port and then clears the flag itself would lose a byte that came
		between the two.

		The COPS waits for the read, as the VIA's CA2 is its handshake: a key
		pressed while the boot ROM tests the machine is there for it when it
		looks for one, the startup menu. A reset forgets the byte left
		unread, though, and the $80 of the reset report that follows is
		replaced by the keyboard id after its time, if unread: the ROM resets
		the COPS before it boots and never reads them. Xenix's boot program,
		if it got the $80, would take it for the $00 of a mouse report, as it
		sign-extends it, and the id and the first key typed for the
		movement.
	*/
	const ifrCA1 = 1 << 1
	if c.handedOver {
		unread := via.Read(13)&ifrCA1 != 0
		if unread && (c.handedByte != copsReset || len(c.queue) == 0 || now < c.handedOverAt+copsByteTime) {
			return
		}
		c.handedOver = false
		c.nextByteAt = max(c.nextByteAt, now+copsByteGap)
	}
	if len(c.queue) == 0 || now < c.nextByteAt {
		return
	}
	c.handedByte = c.queue[0]
	via.SetInputA(c.queue[0])
	c.queue = c.queue[1:]
	active := c.pcr&0x01 != 0
	via.SetCA1(!active)
	via.SetCA1(active)
	c.handedOver = true
	c.handedOverAt = now
	c.nextByteAt = now + copsByteGap
}

// reportMouse queues the movement of the mouse not reported yet
func (c *cops) reportMouse() {
	for c.mouseDx != 0 || c.mouseDy != 0 {
		dx, dy := clampMouse(c.mouseDx), clampMouse(c.mouseDy)
		c.mouseDx -= dx
		c.mouseDy -= dy
		c.queue = append(c.queue, copsMouse, uint8(int8(dx)), uint8(int8(dy)))
	}
}

func clampMouse(d int) int {
	if d > 127 {
		return 127
	}
	if d < -127 {
		return -127
	}
	return d
}

// KeyEvent is a key going down or up, by its Lisa keycode, the rrr nnnn of
// the manual's figure 2-15
func (c *cops) keyEvent(code uint8, down bool) {
	code &= 0x7f
	if down {
		code |= 0x80
	}
	c.queue = append(c.queue, code)
}

func (c *cops) mouseMove(dx int, dy int) {
	c.mouseDx += dx
	c.mouseDy += dy
}

// mouseButton is the button going down or up. The mouse moved before, and
// that goes first: the movement is only reported every few milliseconds, and
// a click going ahead of it would land short of where it was aimed.
func (c *cops) mouseButton(down bool) {
	if c.mouseEnabled {
		c.reportMouse()
	}
	c.keyEvent(0x06, down)
}

// powerKey is the soft power switch on the front
func (c *cops) powerKey() {
	c.queue = append(c.queue, copsReset, copsPowerKey)
}

// profileReset tells if the bit 7 of the port B holds the ProFile on the
// built-in parallel port in reset
func (c *cops) profileReset() bool {
	return c.ddrb&via1PortBReset != 0 && c.orb&via1PortBReset == 0
}
