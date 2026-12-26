package izlisa

import (
	"fmt"
	"os"
)

/*
The ProFile, the 5Mb hard disk of the Lisa 2/5, or the 10Mb one, on a
parallel port: the built-in one, the VIA at $FCD901, or one of the 2-port
card's, see parallel.go and card.go. It is emulated at the level of its
handshake, from the boot ROM's PROREAD and from LisaEm's profile.c.

The lines, on the port B of the VIA:

	PB0  OCD, in: low when a drive is on the cable
	PB1  BSY, in: low while the drive is busy; its rise is also on CA1
	PB2  ENABLE, out: low to enable the drive
	PB3  DIR, out: high when the data goes to the Lisa
	PB4  CMD, out: low when the Lisa asks for the drive's attention
	CA2  the strobe of each byte, pulsed by the VIA on an access to register 1

and, on the built-in port, the bit 7 of the port B of the keyboard VIA, low
to reset the drive. The
data goes both ways on the port A: register 1 strobes the byte, register 15
does not.

A conversation:

 1. The Lisa lowers CMD. The drive goes busy and puts a reply on the bus: $01
    when it waits for a command.
 2. The Lisa answers $55 and raises CMD. Anything else sends the drive back to
    wait. The drive is busy a moment, then ready.
 3. The Lisa sends the six bytes of the command, one per strobe: the command,
    the block in three bytes, the retry count and the sparing threshold. The
    commands are 0 read, 1 write and 2 write and verify.
 4. The Lisa lowers CMD again; the drive replies the command plus 2, and
    after the $55 it is busy reading, or ready to take the data to write.
 5. A read: the Lisa reads four status bytes, the 20 bytes of the tag and the
    512 of the data, one per strobe.
    A write: the Lisa sends the 20 bytes of the tag and the 512 of the data,
    then lowers CMD; the drive replies $06 and after the $55 it is busy
    writing, and then the Lisa reads the four status bytes.

The block $FFFFFF is the spare table, which tells the system what the drive
is: its name, its size and its spares.
*/

const (
	profileTagSize  = 20
	profileBlocks   = 0x2600 // 5Mb, 9728 blocks
	profile10Blocks = 0x4c00 // 10Mb, 19456 blocks

	profileStatusSize = 4
	profileBufferSize = profileStatusSize + profileTagSize + blockSize
	profileCommandLen = 6
	profileBlockLen   = profileTagSize + blockSize

	profileSpareTable = 0xffffff

	profileReplyReady = 0x01
	profileReplyWrite = 0x06
	profileAck        = 0x55

	profileCmdRead        = 0
	profileCmdWrite       = 1
	profileCmdWriteVerify = 2

	// How long the drive is busy after a handshake, and after a read or a
	// write, as LisaEm has them
	profileHandshakeCycles = 100 * CPUClockHz / 1_000_000
	profileBlockCycles     = 1 * CPUClockHz / 1000

	via2PortBOCD    = 1 << 0
	via2PortBBusy   = 1 << 1
	via2PortBEnable = 1 << 2
	via2PortBCmd    = 1 << 4
	via1PortBReset  = 1 << 7
)

type profileState int

const (
	profileIdle       profileState = iota // waiting for CMD
	profileHandshake                      // replied, waiting for CMD to rise
	profileBusy                           // busy until busyUntil
	profileGetCommand                     // taking the six bytes of a command
	profileGetData                        // taking the tag and data to write
	profileSendData                       // the Lisa reads status, tag and data
	profileSendStatus                     // the Lisa reads the status
	profileStateCount
)

// profileAction is something the drive does after an acknowledged reply
type profileAction uint8

const (
	profileDoCommand    profileAction = iota // wait for a command
	profileDoRead                            // read the block of the command
	profileDoTakeData                        // take the data to write
	profileDoWrite                           // write it on the block of the command
	profileDoStatus                          // send a status of no errors
	profileDoSendStatus                      // send the status there is
	widgetDoRead                             // the block of a system read
	widgetDoWrite                            // the block of a system write
	widgetDoIdentity
	widgetDoStatus
	widgetDoSpareTable
)

// profileStep is an action, with the block and how many are left for the ones
// of a system read or write. It is data, and no function, to be saved with the
// rest of the state
type profileStep struct {
	action       profileAction
	block, count int
}

type profile struct {
	port  *parallelPort
	image *blockImage

	// widget is the drive answering as the Widget of the Lisa 2/10, see
	// widget.go
	widget bool

	state     profileState
	reply     uint8
	busyUntil uint64

	// then is what the drive does once the reply is acknowledged and it has
	// been busy, and next the reply when CMD next falls in profileSendData
	// or profileSendStatus, with its own then
	then     profileStep
	next     uint8
	nextThen profileStep

	// command is the command; a Widget's can be longer, and the block to
	// write of its system write follows it, into data
	command [widgetCommandMax]uint8
	cmdLen  int

	// buffer is what goes to the Lisa, status first; data what comes from
	// it to be written, tag first
	buffer  [profileBufferSize]uint8
	readAt  int
	data    [profileBlockLen]uint8
	dataLen int

	// What the Lisa has written to the VIA, as far as the drive cares
	ora, ddra, orb, ddrb uint8
	cmd                  bool
	inReset              bool
}

func newProfile(port *parallelPort) *profile {
	return &profile{port: port}
}

// openProfile opens a ProFile image, making a blank one of 5 or 10Mb if there
// is no file: Disk Copy 4.2, or whole blocks if its name ends in .image
func openProfile(filename string, mb int) (*blockImage, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		blocks := profileBlocks
		if mb == 10 {
			blocks = profile10Blocks
		}
		image := newBlockImage(blocks, profileTagSize)
		image.filename = filename
		image.name = "ProFile"
		image.whole = isWholeImage(filename)
		image.dirty = true
		return image, image.flush()
	}
	image, err := loadBlockImage(filename, profileTagSize)
	if err != nil {
		return nil, err
	}
	if image.blocks < 2 || image.blocks > 0xfffff0 {
		return nil, fmt.Errorf("%v: %v blocks is no ProFile", filename, image.blocks)
	}
	return image, nil
}

// openWidget opens the image of a Widget, making a blank one of 10Mb if there
// is no file
func openWidget(filename string) (*blockImage, error) {
	if _, err := os.Stat(filename); os.IsNotExist(err) {
		image := newBlockImage(widgetBlocks, profileTagSize)
		image.filename = filename
		image.name = "Widget"
		image.whole = isWholeImage(filename)
		image.dirty = true
		return image, image.flush()
	}
	return openProfile(filename, 10)
}

func (p *profile) attached() bool {
	return p.image != nil
}

func (p *profile) busy() bool {
	return p.state == profileHandshake || p.state == profileBusy
}

// portB is what the drive puts on the inputs of the port B
func (p *profile) portB(input uint8) uint8 {
	if p.attached() {
		input &^= via2PortBOCD
	}
	if p.attached() && p.busy() {
		input &^= via2PortBBusy
	}
	return input
}

// viaWrite follows the writes to the parallel port VIA
func (p *profile) viaWrite(reg uint8, value uint8) {
	switch reg {
	case 0:
		p.orb = value
	case 1, 15:
		p.ora = value
	case 2:
		p.ddrb = value
	case 3:
		p.ddra = value
	}
	if !p.attached() {
		return
	}

	// A byte strobed in while the drive takes a command or data
	if reg == 1 {
		switch p.state {
		case profileGetCommand:
			if p.cmdLen < p.commandLength() {
				p.command[p.cmdLen] = value
				p.cmdLen++
			} else if p.widget && p.dataLen < len(p.data) {
				p.data[p.dataLen] = value
				p.dataLen++
			}
		case profileGetData:
			if p.dataLen < len(p.data) {
				p.data[p.dataLen] = value
				p.dataLen++
			}
		}
	}

	enabled := p.ddrb&via2PortBEnable == 0 || p.orb&via2PortBEnable == 0
	cmd := enabled && p.ddrb&via2PortBCmd != 0 && p.orb&via2PortBCmd == 0
	if cmd != p.cmd {
		p.cmd = cmd
		if cmd {
			p.cmdLowered()
		} else {
			p.cmdRaised()
		}
		p.port.update()
	}
}

// viaRead puts the drive's byte on the bus before the processor reads the
// port A, and moves to the next on a strobed read
func (p *profile) viaRead(reg uint8, after bool) {
	if !p.attached() || (reg != 1 && reg != 15) {
		return
	}
	if !after {
		p.port.via.SetInputA(p.busByte())
		return
	}
	if reg == 1 && (p.state == profileSendData || p.state == profileSendStatus) {
		p.readAt++
		if p.state == profileSendStatus && p.readAt >= profileStatusSize {
			p.readAt = 0
		}
		if p.readAt >= profileBufferSize {
			p.readAt = 0
		}
	}
}

func (p *profile) busByte() uint8 {
	switch p.state {
	case profileHandshake, profileBusy:
		return p.reply
	case profileSendData, profileSendStatus:
		return p.buffer[p.readAt]
	}
	return 0
}

// commandLength is how many bytes of the command the drive keeps: the six
// of the ProFile, or a Widget's own, which tells its length
func (p *profile) commandLength() int {
	if p.widget && p.cmdLen > 0 && p.command[0]>>4 != 0 {
		return int(p.command[0]&0x0f) + 1
	}
	return profileCommandLen
}

func (p *profile) cmdLowered() {
	switch p.state {
	case profileGetCommand:
		p.decode()
	case profileGetData:
		p.replyWith(p.next, p.nextThen)
	case profileSendData, profileSendStatus:
		p.replyWith(p.next, p.nextThen)
	case profileIdle:
		p.replyReady()
	}
}

func (p *profile) replyWith(reply uint8, then profileStep) {
	p.reply = reply
	p.then = then
	p.state = profileHandshake
}

// replyReady is the drive waiting for a command
func (p *profile) replyReady() {
	p.replyWith(profileReplyReady, profileStep{action: profileDoCommand})
}

// do is what the acknowledged reply called for
func (p *profile) do(step profileStep) {
	switch step.action {
	case profileDoCommand:
		p.cmdLen = 0
		p.dataLen = 0
		p.state = profileGetCommand
	case profileDoRead:
		p.readBlock(p.block())
		p.sendThenReady(profileSendData)
	case profileDoTakeData:
		p.dataLen = 0
		p.state = profileGetData
		p.next, p.nextThen = profileReplyWrite, profileStep{action: profileDoWrite}
	case profileDoWrite:
		p.writeBlock(p.block())
		p.sendThenReady(profileSendStatus)
	case profileDoStatus:
		clear(p.buffer[:profileStatusSize])
		p.sendThenReady(profileSendStatus)
	case profileDoSendStatus:
		p.sendThenReady(profileSendStatus)
	default:
		p.widgetDo(step)
	}
}

// sendThenReady leaves what is in the buffer for the Lisa to read, the
// status only or all of it, and the drive ready for a command after it
func (p *profile) sendThenReady(state profileState) {
	p.state = state
	p.next, p.nextThen = profileReplyReady, profileStep{action: profileDoCommand}
}

// decode answers the command the Lisa has sent
func (p *profile) decode() {
	if p.widget && p.command[0]>>4 != 0 {
		p.widgetCommand()
		return
	}
	switch p.command[0] {
	case profileCmdRead:
		p.replyWith(profileCmdRead+2, profileStep{action: profileDoRead})
	case profileCmdWrite, profileCmdWriteVerify:
		p.replyWith(p.command[0]+2, profileStep{action: profileDoTakeData})
	default:
		p.replyWith(p.command[0]+2, profileStep{action: profileDoStatus})
	}
}

func (p *profile) cmdRaised() {
	if p.state != profileHandshake {
		return
	}
	if p.ora != profileAck {
		p.state = profileIdle
		return
	}
	p.state = profileBusy
	delay := uint64(profileHandshakeCycles)
	if p.reply != profileReplyReady {
		delay = profileBlockCycles
	}
	p.busyUntil = p.port.lisa.cycles + delay
}

// tick ends the busy times, and follows the reset line
func (p *profile) tick() {
	if !p.attached() {
		return
	}
	reset := p.port.resetAsserted()
	if reset != p.inReset {
		p.inReset = reset
		if reset {
			p.state = profileIdle
			p.port.update()
		}
	}

	if p.state == profileBusy && p.port.lisa.cycles >= p.busyUntil {
		// What the acknowledged reply called for
		p.readAt = 0
		p.do(p.then)
		p.port.update()
	}
}

func (p *profile) block() int {
	return int(p.command[1])<<16 | int(p.command[2])<<8 | int(p.command[3])
}

func (p *profile) readBlock(block int) {
	clear(p.buffer[:])
	switch {
	case block == profileSpareTable && p.widget:
		p.widgetIdentity(p.buffer[profileStatusSize:])
	case block == profileSpareTable:
		p.spareTable(p.buffer[profileStatusSize:])
	case block >= p.image.blocks:
		p.buffer[3] |= 0x40 // the block number is invalid
	default:
		p.image.read(block,
			p.buffer[profileStatusSize:profileStatusSize+profileTagSize],
			p.buffer[profileStatusSize+profileTagSize:])
	}
}

func (p *profile) writeBlock(block int) {
	clear(p.buffer[:profileStatusSize])
	if block >= p.image.blocks || p.image.readOnly {
		p.buffer[3] |= 0x40
		return
	}
	p.image.write(block, p.data[:profileTagSize], p.data[profileTagSize:])
}

/*
spareTable is what the drive answers for the block $FFFFFF, from the tag on:
a 13 byte name, the device number, the firmware revision, the blocks, the
bytes in a block, the spares and how many are in use, the bad blocks, and the
lists of spared and bad blocks, empty, each ended by $FFFFFF.

The 5Mb ProFile is "PROFILE" and the device $000000, the 10Mb one "PROFILE
10M" and $000010 (from LisaEm). An image larger than 5Mb answers as a 10Mb
one, with its own number of blocks.
*/
func (p *profile) spareTable(out []uint8) {
	blocks := p.image.blocks
	name, device := "PROFILE     ", uint8(0x00)
	if blocks > profileBlocks {
		name, device = "PROFILE 10M ", 0x10
	}
	table := append([]uint8(name), 0,
		0x00, 0x00, device, // device number

		0x03, 0x98, // firmware 3.98
		uint8(blocks>>16), uint8(blocks>>8), uint8(blocks),
		0x02, 0x14, // 532 bytes a block
		32, 0, 0, // spares, spares in use, bad blocks
		0xff, 0xff, 0xff,
	)
	copy(out, table)
}

func (p *profile) flush() error {
	if p.image == nil {
		return nil
	}
	return p.image.flush()
}
