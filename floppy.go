package izlisa

/*
The floppy controller of the Lisa 2 is a 6504 with its own 4Kb ROM, driving
the 400K Sony drive, and 1Kb of RAM it shares with the main processor on the
odd bytes of $FCC001-$FCC7FF. The 6504 is not run: the controller is emulated
at the level of the commands the boot ROM and the system write to that RAM.
See the Lisa Hardware Manual, section 2.5.1, and the boot ROM routines
TWGBOOT, TWGREAD, CMDCHK and CLRFDIR, which are what is followed when the two
disagree.

The shared RAM, by byte index (the address is $FCC001 plus twice the index):

	$00   the go byte: the command, zeroed by the controller when it takes it
	        $81 execute the function in $01      $86 enable the interrupts in $01
	        $83 seek                             $87 disable the interrupts in $01
	        $84 call the 6504 code at $01-$02    $88 loop in RAM
	        $85 clear the interrupt bits in $01  $89 loop in ROM
	$01   the function for $81: 0 read, 1 write, 2 unclamp (eject), 3 format,
	      4 verify, 5 format a track, 6 verify a track, 7 read and 8 write
	      without checksum, 9 clamp. The mask for $85, $86 and $87.
	$02   the drive, $80 the Sony of a Lisa 2, $00 the other
	$03   the side
	$04   the sector
	$05   the track
	$06   the speed
	$07   the format confirmation, $FF
	$08   the error status of the last function, 0 when it went well
	$09   the interleave
	$0A   the drive type: 0 Twiggy, 1 a Sony, 2 two Sonys
	$0B   the result of the controller's self test, 0 when it went well
	$18   the controller ROM version: $A8 for the Lisa 2, $88 the 2/10
	$2F   the interrupt status
	$C0-$FF the parameter memory of the system, battery backed
	$1F4  the 12 bytes of the tag of the sector, then its 512 bytes of data

The interrupt status has a nibble for each drive, the high one for the drive
$80: the bit 0 is the disk in place, 1 the eject button pushed, 2 the
function finished, and 3 is set when any of the others is. The mask has the
bit 3 of each nibble. FDIR, the interrupt to the processor, is high while an
enabled nibble has its bit 3 set; it is wired to the bit 4 of the port B of
the keyboard VIA and to the interrupt level 1.

The controller says it is alive with DSKDIAG, the bit 6 of the port B of the
parallel port VIA, high when it is ready to take a command.
*/

const (
	floppySharedSize = 1024

	fdGoByte    = 0x00
	fdFunction  = 0x01
	fdDrive     = 0x02
	fdSide      = 0x03
	fdSector    = 0x04
	fdTrack     = 0x05
	fdConfirm   = 0x07
	fdStatus    = 0x08
	fdDriveType = 0x0a
	fdSelfTest  = 0x0b
	fdRomVer    = 0x18
	fdDiskIn    = 0x20 // $FF while a diskette is clamped
	fdMotor     = 0x21
	fdDriveOK   = 0x23 // $FF: the drive is there
	fdIntMask   = 0x2d // a copy of the interrupt mask
	fdIntMasked = 0x2e // the interrupt status through the mask
	fdIntStatus = 0x2f
	fdBuffer    = 0x1f4
	fdData      = fdBuffer + disketteTagSize

	fdCmdExecute      = 0x81
	fdCmdSeek         = 0x83
	fdCmdCall         = 0x84
	fdCmdClearStatus  = 0x85
	fdCmdEnableInts   = 0x86
	fdCmdDisableInts  = 0x87
	fdCmdLoopInRAM    = 0x88
	fdCmdLoopInROM    = 0x89
	fdFuncRead        = 0
	fdFuncWrite       = 1
	fdFuncUnclamp     = 2
	fdFuncFormat      = 3
	fdFuncVerify      = 4
	fdFuncFormatTrack = 5
	fdFuncVerifyTrack = 6
	fdFuncReadRaw     = 7
	fdFuncWriteRaw    = 8
	fdFuncClamp       = 9

	fdErrNoDisk       = 7
	fdErrWriteProtect = 20
	fdErrReadWrite    = 23

	// The bits of a nibble of the interrupt status
	fdIntDiskIn  = 1 << 0
	fdIntButton  = 1 << 1
	fdIntDone    = 1 << 2
	fdIntSummary = 1 << 3

	sonyDrive        = 0x80
	romVersionLisa2  = 0xa8
	driveTypeOneSony = 1

	// How long the controller takes to take a command, and to carry out a
	// read or a write. A real sector takes some tens of milliseconds, here
	// it is less, but still not at once.
	fdCommandCycles  = 50 * CPUClockHz / 1_000_000
	fdFunctionCycles = 1 * CPUClockHz / 1000
)

type floppyController struct {
	lisa   *Lisa
	shared [floppySharedSize]uint8

	disk *diskette

	interruptMask uint8
	interruptBits uint8

	// pendingAt is when the command in the go byte is taken, zero when
	// there is none; doneAt when the function it started finishes
	pendingAt uint64
	doneAt    uint64

	pram parameterMemory
}

func newFloppyController(lisa *Lisa) *floppyController {
	return &floppyController{lisa: lisa}
}

// reset is the controller starting: its self test leaves its results
func (f *floppyController) reset() {
	f.shared[fdGoByte] = 0
	f.shared[fdDriveType] = driveTypeOneSony
	f.shared[fdSelfTest] = 0
	f.shared[fdRomVer] = romVersionLisa2
	f.shared[fdMotor] = 0xff
	f.shared[fdDriveOK] = 0xff
	f.shared[fdDiskIn] = 0
	f.interruptMask = 0
	f.interruptBits = 0
	f.pendingAt = 0
	f.doneAt = 0
	if f.disk != nil {
		f.shared[fdDiskIn] = 0xff
		f.raise(fdIntDiskIn)
	}
	f.updateSummary()
}

// access is an access to the I/O space of the controller. Only the odd
// bytes are wired.
func (f *floppyController) access(offset uint32, write bool, value uint8) uint8 {
	if offset&1 == 0 {
		return unmappedValue
	}
	index := (offset >> 1) & (floppySharedSize - 1)
	if !write {
		return f.shared[index]
	}
	f.shared[index] = value
	if index == fdGoByte && value != 0 {
		f.pendingAt = f.lisa.cycles + fdCommandCycles
	}
	return 0
}

// alive is DSKDIAG, the controller ready for a command
func (f *floppyController) alive() bool {
	return f.pendingAt == 0
}

// interruptAsserted is FDIR
func (f *floppyController) interruptAsserted() bool {
	return f.interruptBits&f.interruptMask&(fdIntSummary<<4|fdIntSummary) != 0
}

func (f *floppyController) tick() {
	now := f.lisa.cycles
	if f.pendingAt != 0 && now >= f.pendingAt {
		f.pendingAt = 0
		f.command(f.shared[fdGoByte])
		f.shared[fdGoByte] = 0
	}
	if f.doneAt != 0 && now >= f.doneAt {
		f.doneAt = 0
		f.raise(fdIntDone)
	}
}

func (f *floppyController) command(cmd uint8) {
	mask := f.shared[fdFunction]
	switch cmd {
	case fdCmdExecute:
		f.execute()
	case fdCmdClearStatus:
		f.interruptBits &^= mask
		f.updateSummary()
	case fdCmdEnableInts:
		f.interruptMask |= mask
		f.updateSummary()
	case fdCmdDisableInts:
		f.interruptMask &^= mask
		f.updateSummary()
	case fdCmdSeek, fdCmdCall, fdCmdLoopInRAM, fdCmdLoopInROM:
		// Nothing to emulate
	}
	f.lisa.updateInterrupts()
}

// raise sets a bit of the nibble of the Sony drive
func (f *floppyController) raise(bit uint8) {
	f.interruptBits |= bit << 4
	f.updateSummary()
	f.lisa.updateInterrupts()
}

func (f *floppyController) updateSummary() {
	bits := f.interruptBits &^ (fdIntSummary<<4 | fdIntSummary)
	if bits&0x70 != 0 {
		bits |= fdIntSummary << 4
	}
	if bits&0x07 != 0 {
		bits |= fdIntSummary
	}
	f.interruptBits = bits
	f.shared[fdIntStatus] = bits
	f.shared[fdIntMask] = f.interruptMask
	f.shared[fdIntMasked] = bits & f.interruptMask
}

// execute carries out a function of the drive. Only the Sony is there.
func (f *floppyController) execute() {
	function := f.shared[fdFunction]
	status := uint8(0)
	if f.shared[fdDrive] != sonyDrive || f.disk == nil {
		status = fdErrNoDisk
	} else {
		status = f.executeOnDisk(function)
	}
	f.shared[fdStatus] = status
	f.doneAt = f.lisa.cycles + fdFunctionCycles
}

func (f *floppyController) executeOnDisk(function uint8) uint8 {
	d := f.disk
	block := d.blockOf(int(f.shared[fdTrack]), int(f.shared[fdSide]), int(f.shared[fdSector]))

	switch function {
	case fdFuncRead, fdFuncReadRaw:
		if block < 0 {
			return fdErrReadWrite
		}
		d.read(block, f.shared[fdBuffer:fdData], f.shared[fdData:fdData+blockSize])

	case fdFuncWrite, fdFuncWriteRaw:
		if d.readOnly {
			return fdErrWriteProtect
		}
		if block < 0 {
			return fdErrReadWrite
		}
		d.write(block, f.shared[fdBuffer:fdData], f.shared[fdData:fdData+blockSize])

	case fdFuncFormat:
		if d.readOnly {
			return fdErrWriteProtect
		}
		if f.shared[fdConfirm] != 0xff {
			return fdErrReadWrite
		}
		clear(d.data)
		clear(d.tags)
		d.dirty = true

	case fdFuncUnclamp:
		f.eject()

	case fdFuncVerify, fdFuncFormatTrack, fdFuncVerifyTrack, fdFuncClamp:
		// Nothing to do on an image
	}
	return 0
}

// insert puts a diskette in the drive, which tells the processor
func (f *floppyController) insert(d *diskette) {
	f.disk = d
	f.shared[fdDiskIn] = 0xff
	f.raise(fdIntDiskIn)
}

func (f *floppyController) eject() {
	if f.disk == nil {
		return
	}
	f.disk.flush()
	f.disk = nil
	f.shared[fdDiskIn] = 0
}

// flush writes the diskette in the drive back to its file
func (f *floppyController) flush() error {
	if f.disk == nil {
		return nil
	}
	return f.disk.flush()
}
