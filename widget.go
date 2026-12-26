package izlisa

/*
The Widget, the 10Mb hard disk inside the Lisa 2/10, on the built-in
parallel port. It takes the ProFile's handshake and its three commands, so it
is the ProFile of profile.go with what more it has, emulated from Apple's
Widget Firmware Specification (May 1984) and the source of its firmware,
revision 1-A.4.4, both on Bitsavers.

A command of its own starts with a byte whose high nibble is its kind, 1 for
the diagnostic commands and 2 for the system ones, and whose low nibble is
how many bytes follow; then the instruction, its parameters and a check byte,
the ones' complement of the sum of the others. The reply to each is its own:

	$12 $00 chk              Read ID: the identity block       reply $02
	$13 $01 n chk            Read Controller Status n          reply $03
	$12 $0D chk              Read Spare Table                  reply $0F
	$26 $00 count block chk  System Read, of count blocks      reply $22
	$26 $01 count block chk  System Write, of count blocks     reply $23

and the other diagnostic instructions reply the instruction plus 2 and are
done at once. The block is three bytes, as in a ProFile command.

A system read sends each block as a ProFile read does, the status and then
the block; between two, the Lisa lowers CMD, the drive replies $22 again and
after the $55 it is busy reading the next. After the last the reply is the
$01 of a drive waiting for a command.

A system write takes the first block right after the command, with no
handshake between them (the firmware keeps commands 7 bytes before its write
buffer). After the $23 and the $55 the drive is busy writing; then, while
there are more, it is ready for the next block, which the Lisa sends and ends
by lowering CMD for another $23. After the last it replies $27, and after
that $55 the status is there to read, before the $01.

The ProFile read of the block $FFFFFF is the identity block, as Read ID.
*/

const (
	widgetCommandMax = 8
	widgetBlocks     = 0x4c00 // 10Mb, 19456 blocks

	widgetKindDiagnostic = 1
	widgetKindSystem     = 2

	widgetReadID         = 0x00
	widgetReadStatus     = 0x01
	widgetReadSpareTable = 0x0d
	widgetSysRead        = 0x00
	widgetSysWrite       = 0x01

	widgetReplySysRead  = 0x22
	widgetReplySysWrite = 0x23
	widgetReplyWriteEnd = 0x27
)

// widgetCommand answers a command of the Widget's own
func (p *profile) widgetCommand() {
	kind := p.command[0] >> 4
	instruction := p.command[1]
	switch {
	case kind == widgetKindSystem && instruction == widgetSysRead:
		count, block := p.widgetCountBlock()
		p.replyWith(widgetReplySysRead, profileStep{widgetDoRead, block, count})
	case kind == widgetKindSystem && instruction == widgetSysWrite:
		count, block := p.widgetCountBlock()
		p.replyWith(widgetReplySysWrite, profileStep{widgetDoWrite, block, count})
	case kind == widgetKindDiagnostic && instruction == widgetReadID:
		p.replyWith(instruction+2, profileStep{action: widgetDoIdentity})
	case kind == widgetKindDiagnostic && instruction == widgetReadStatus:
		p.replyWith(instruction+2, profileStep{action: widgetDoStatus})
	case kind == widgetKindDiagnostic && instruction == widgetReadSpareTable:
		p.replyWith(instruction+2, profileStep{action: widgetDoSpareTable})
	default:
		p.replyWith(instruction+2, profileStep{action: profileDoStatus})
	}
}

// widgetDo is do for the actions of the Widget's own
func (p *profile) widgetDo(step profileStep) {
	switch step.action {
	case widgetDoRead:
		p.widgetRead(step.block, step.count)
	case widgetDoWrite:
		p.widgetWrite(step.block, step.count)
	case widgetDoIdentity:
		clear(p.buffer[:])
		p.widgetIdentity(p.buffer[profileStatusSize:])
		p.sendThenReady(profileSendData)
	case widgetDoStatus:
		clear(p.buffer[:profileStatusSize])
		p.widgetStatus(p.command[2], p.buffer[:profileStatusSize])
		p.sendThenReady(profileSendStatus)
	case widgetDoSpareTable:
		clear(p.buffer[:])
		widgetSpareTable(p.buffer[profileStatusSize:])
		p.sendThenReady(profileSendData)
	}
}

func (p *profile) widgetCountBlock() (int, int) {
	count := int(p.command[2])
	block := int(p.command[3])<<16 | int(p.command[4])<<8 | int(p.command[5])
	return max(count, 1), block
}

// widgetRead reads a block of a system read, and the reply that comes for
// the next, if there is one
func (p *profile) widgetRead(block, count int) {
	p.readBlock(block)
	if count <= 1 {
		p.sendThenReady(profileSendData)
		return
	}
	p.state = profileSendData
	p.next, p.nextThen = widgetReplySysRead, profileStep{widgetDoRead, block + 1, count - 1}
}

// widgetWrite writes a block of a system write, from p.data, and is ready for
// the next, or ends the write
func (p *profile) widgetWrite(block, count int) {
	p.writeBlock(block)
	p.dataLen = 0
	if count > 1 {
		p.state = profileGetData
		p.next, p.nextThen = widgetReplySysWrite, profileStep{widgetDoWrite, block + 1, count - 1}
		return
	}
	p.state = profileSendStatus
	p.next, p.nextThen = widgetReplyWriteEnd, profileStep{action: profileDoSendStatus}
}

/*
widgetIdentity is the identity block of a Widget-10, as the firmware has it
in DeviceParams: its name, the device $0001 with the size and type nibbles
both 0 (10Mb, a system drive), the firmware revision $1A44, the blocks, 532
bytes a block, 514 cylinders, 2 heads, 19 sectors, 76 possible spares, then
the spares and bad blocks in use, none, and the format offset.
*/
func (p *profile) widgetIdentity(out []uint8) {
	blocks := p.image.blocks
	identity := append([]uint8("Widget-10    "),
		0x00, 0x01, 0x00, // a 10Mb system Widget
		0x1a, 0x44, // firmware 1-A.4.4
		uint8(blocks>>16), uint8(blocks>>8), uint8(blocks),
		0x02, 0x14, // 532 bytes a block
		0x02, 0x02, // 514 cylinders
		2,              // heads
		19,             // sectors
		0x00, 0x00, 76, // possible spares
		0x00, 0x00, 0x00, // spares
		0x00, 0x00, 0x00, // bad blocks
		0x00, 0x00, 0x00, 0x00, // format offset
	)
	copy(out, identity)
}

/*
widgetStatus is one of the eight statuses of Read Controller Status, by its
number: 0 the standard status, of no error, 1 the last logical block, 2 the
seek address and 3 the cylinder, 4 the internal status, 5 the state
registers, with the self-test passed, the drive ready and its state machine
idle, 6 the exception registers and 7 the last seek address. The ones not
filled in are zero.
*/
func (p *profile) widgetStatus(which uint8, out []uint8) {
	switch which & 0x0f {
	case 5:
		// byte 1 the self-test result, 0 passed; byte 2 port 2 of the
		// controller, ECCERR and START inactive high; byte 3 its status
		// port: CRCERR and WRTNVLD inactive high, the servo ready
		out[2] = 0x03
		out[3] = 0xe0
	}
}

/*
widgetSpareTable is the spare table of a Widget-10 as its firmware's
Init_SprTbl leaves it on a newly formatted drive, the one Read Spare Table
sends raw. In SpareArray order:

	  0  the password $F0783C1E
	  4  the time stamp, 1 after the one update
	  8  the format offset and interleave, 0 and 1 here
	 10  128 segment heads, one for each 1024 blocks: $80, none, or the
	     index of the first spare holding a block of the segment
	138  the spares and the bad blocks in use, 0 and 0
	140  the bitmap of the 76 spares, the first bit the high one
	150  the 76 spares, 4 bytes each: flags, the block's bits 8 and 9, its
	     low byte, and the index of the next spare of the segment
	454  the map of the 19 sectors: each 12 after the one before, mod 19
	473  the checksum, the sum of all the bytes before it
	475  the password again
	479  the zone table, 514/16 bytes

The two spares in use are the spare table itself, in its two copies at the
blocks $001955 and $0032AA; each is in the spare whose index is the
middle byte of its block, as GetNewSpare picks on a 10Mb Widget, with the
flags $F8: end of list, used, usable, a spare, of the spare table type.
*/
func widgetSpareTable(out []uint8) {
	const (
		segments = 10
		counts   = segments + 128
		bitmap   = counts + 2
		spares   = bitmap + 10
		sectors  = spares + 76*4
		checksum = sectors + 19
		password = checksum + 2
	)
	pw := []uint8{0xf0, 0x78, 0x3c, 0x1e}
	copy(out[0:], pw)
	out[7] = 1
	out[9] = 1
	for i := range 128 {
		out[segments+i] = 0x80
	}
	for _, block := range []int{0x001955, 0x0032aa} {
		index := block >> 8 & 0xff
		out[segments+block>>10] = uint8(index)
		out[bitmap+index>>3] |= 0x80 >> (index & 7)
		out[spares+4*index] = 0xf8
		out[spares+4*index+1] = uint8(block>>8) & 0x03
		out[spares+4*index+2] = uint8(block)
	}
	sector := 0
	for i := range 19 {
		out[sectors+i] = uint8(sector)
		sector = (sector + 12) % 19
	}
	sum := 0
	for _, b := range out[:checksum] {
		sum += int(b)
	}
	out[checksum] = uint8(sum >> 8)
	out[checksum+1] = uint8(sum)
	copy(out[password:], pw)
}
