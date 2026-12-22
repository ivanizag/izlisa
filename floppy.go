package izlisa

import (
	"fmt"
	"os"
)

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

LisaTest checks the controller with the commands the system doesn't use:

  - $88 takes the go byte and leaves the controller waiting in its ROM, deaf
    to the go byte, so the processor can test the shared RAM. Writing $69
    and then $96 to the go byte makes it start again from cold: its self
    test, with DSKDIAG low, and its results in the RAM. $89 loops for good,
    until a reset.
  - $84 has the 6504 call the code at the address in $01-$02, which is in
    the shared RAM. Its code is not run: the one routine LisaTest sends
    takes the shared RAM from the processor, with a store to $0419, waits
    and gives it back, with $0418. An access of the processor while it is
    away times out with a bus error, which is what LisaTest waits for. So a
    call to a routine that starts with STA $0419 takes the RAM away for
    the time of that wait.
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
	fdCmdWaitInROM    = 0x88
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

	sonyDrive       = 0x80
	romVersionLisa2 = 0xa8
	// The 2/10's: its bits 5 and 6 clear, for "fast timers and an internal
	// disk", which the boot ROM's SETTYPE reads as system type 3
	romVersionLisa210 = 0x88
	driveTypeOneSony  = 1

	// How long the controller takes to take a command, and to carry out a
	// read or a write. A real sector takes some tens of milliseconds, here
	// it is less, but still not at once.
	fdCommandCycles  = 50 * CPUClockHz / 1_000_000
	fdFunctionCycles = 1 * CPUClockHz / 1000

	// The cold start sequence, written to the go byte one after the other
	fdColdStart1 = 0x69
	fdColdStart2 = 0x96
	// How long the self test of a cold start keeps DSKDIAG low
	fdSelfTestCycles = 10 * CPUClockHz / 1000
	// How long the controller of the 2/10 keeps DSKDIAG high after the
	// cold start sequence, before its self test: LisaTest's copy for the
	// 2/10 waits some 0.15s and then for DSKDIAG high, low and high again
	fdColdReadyCycles = 300 * CPUClockHz / 1000

	// The routine that takes the shared RAM from the processor starts with
	// STA $0419, on the 2/10 STA $0819: its controller has its I/O at
	// $0800, not $0400. The 6504 runs at the CPU clock divided by 2.5; the
	// routine waits in a loop of 255 times 5 of its cycles, and then some.
	fdTakeRAM0, fdTakeRAM1         = 0x8d, 0x19
	fdIOPageLisa2, fdIOPageLisa210 = 0x04, 0x08
	fdTakeRAMCycles                = (255*5 + 10) * 5 / 2

	/*
		The routine LisaTest's copy for the 2/10 has the controller call,
		at $0300, starts with STA $081C. On that controller $081C drops
		DSKDIAG and $081D raises it, and the routine does: low for a loop
		of 128, high for 16 of 256, low while it reads and writes a page
		256 times, and high; the go byte stays until it returns. LisaTest
		waits for each, and checks meanwhile that the shared RAM keeps what
		it had. In CPU cycles, 2.5 for each of the 6504.
	*/
	fdDiagLow0, fdDiagLow1 = 0x8d, 0x1c
	fdDiagFirstLow         = (5 + 128*5) * 5 / 2
	fdDiagHigh             = (2 + 16*(256*5+5) + 12) * 5 / 2
	fdDiagSecondLow        = (256*(256*16+5) + 10) * 5 / 2

	/*
		MacWorks XL asks if the diskette is write protected with a routine
		of its own at $0200: JSR ReadWp, of the controller's ROM, $1302 on
		the 88 and $1320 on the A8, which leaves the carry set when the
		diskette is not protected; then LDA #0, TAX, BCS +1, DEX, STX $08,
		STA $06, RTS: the byte 8 is 0 if not protected and $FF if it is,
		and the byte 6, that MacWorks waits on, is cleared. The ROM 88's
		sources on Bitsavers name ReadWp, and the A8 ROM has it at $1320.
	*/
	fdJSR                                = 0x20
	fdReadWpLisa2, fdReadWpLisa210       = 0x1320, 0x1302
	fdMacWorksWpRoutine                  = "\xa9\x00\xaa\xb0\x01\xca\x86\x08\x85\x06\x60"
	fdMacWorksWpResult, fdMacWorksWpDone = 0x08, 0x06
)

type floppyController struct {
	lisa   *Lisa
	shared [floppySharedSize]uint8

	disk *diskette

	// queue are the files of the diskettes that go in, one after the other,
	// each when the one before is ejected, nextAt after it: a person takes a
	// moment, and the systems look for the drive empty before they look for
	// a diskette. Each is read when it goes in, so that a file named twice
	// has what was written to it the first time, as the Office System's
	// installer wants of its first diskette.
	queue  []string
	nextAt uint64

	interruptMask uint8
	interruptBits uint8

	// pendingAt is when the command in the go byte is taken, zero when
	// there is none; doneAt when the function it started finishes
	pendingAt uint64
	doneAt    uint64

	// waiting is the controller in its ROM after $88, deaf to the go byte
	// but for the cold start sequence; coldStart1 is the first byte of it
	// written; looping is after $89. selfTestAt is when the self test of a
	// cold start ends, zero when there is none. awayUntil is when the
	// processor gets the shared RAM back.
	waiting    bool
	coldStart1 bool
	looping    bool
	selfTestAt uint64
	awayUntil  uint64
	// readyUntil is when the 2/10's controller starts its self test after
	// a cold start; DSKDIAG is high until then
	readyUntil uint64
	// diagLowUntil, diagHighUntil and diagEnd are the times of the routine
	// that drops and raises DSKDIAG on the 2/10, see fdDiagLow0; diagEnd
	// zero when there is none
	diagLowUntil  uint64
	diagHighUntil uint64
	diagEnd       uint64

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
	if f.lisa.config.hasWidget() {
		f.shared[fdRomVer] = romVersionLisa210
	}
	f.shared[fdMotor] = 0xff
	f.shared[fdDriveOK] = 0xff
	f.shared[fdDiskIn] = 0
	f.interruptMask = 0
	f.interruptBits = 0
	f.pendingAt = 0
	f.doneAt = 0
	f.waiting = false
	f.coldStart1 = false
	f.looping = false
	f.selfTestAt = 0
	f.awayUntil = 0
	f.readyUntil = 0
	f.diagEnd = 0
	if f.disk != nil {
		f.shared[fdDiskIn] = 0xff
		f.raise(fdIntDiskIn)
	}
	f.updateSummary()
}

// access is an access to the I/O space of the controller. The RAM is on the
// low half of the data bus, and doesn't look at which half the processor
// wants: a read of an even byte gets nothing, but a write of one is a write,
// as the 68000 puts a byte on both halves. A word write has its even byte
// first, and its odd byte, the one that is on the low half, then overwrites
// it. LisaTest writes the go byte at the even address.
func (f *floppyController) access(offset uint32, write bool, value uint8) uint8 {
	if offset&1 == 0 && !write {
		return unmappedValue
	}
	index := (offset >> 1) & (floppySharedSize - 1)
	if !write {
		return f.shared[index]
	}
	f.shared[index] = value
	if index != fdGoByte {
		return 0
	}
	switch {
	case f.looping:
	case f.waiting:
		if f.coldStart1 && value == fdColdStart2 {
			f.startCold()
		}
		f.coldStart1 = value == fdColdStart1
	case value != 0:
		f.pendingAt = f.lisa.cycles + fdCommandCycles
	}
	return 0
}

// startCold is the controller starting again, as from a reset, after the
// cold start sequence. The parameter memory stays.
func (f *floppyController) startCold() {
	f.reset()
	f.selfTestAt = f.lisa.cycles + fdSelfTestCycles
	if f.lisa.config.hasWidget() {
		f.readyUntil = f.lisa.cycles + fdColdReadyCycles
		f.selfTestAt += fdColdReadyCycles
	}
}

// away is when the 6504 has the shared RAM, and an access of the processor
// to it times out
func (f *floppyController) away() bool {
	return f.awayUntil != 0 && f.lisa.cycles < f.awayUntil
}

// alive is DSKDIAG, the controller ready for a command
func (f *floppyController) alive() bool {
	now := f.lisa.cycles
	if f.readyUntil != 0 && now < f.readyUntil {
		return true
	}
	if f.diagEnd != 0 {
		return now >= f.diagLowUntil && now < f.diagHighUntil
	}
	return f.pendingAt == 0 && f.selfTestAt == 0 && !f.waiting && !f.looping
}

// interruptAsserted is FDIR
func (f *floppyController) interruptAsserted() bool {
	return f.interruptBits&f.interruptMask&(fdIntSummary<<4|fdIntSummary) != 0
}

func (f *floppyController) tick() {
	now := f.lisa.cycles
	if f.selfTestAt != 0 && now >= f.selfTestAt {
		f.selfTestAt = 0
	}
	if f.nextAt != 0 && now >= f.nextAt {
		f.nextAt = 0
		if f.disk == nil && len(f.queue) > 0 {
			filename := f.queue[0]
			f.queue = f.queue[1:]
			if d, err := loadDiskette(filename); err != nil {
				fmt.Fprintf(os.Stderr, "the next diskette can not go in: %v\n", err)
			} else {
				f.insert(d)
				fmt.Printf("%v inserted from the queue\n", filename)
			}
		}
	}
	if f.pendingAt != 0 && now >= f.pendingAt {
		f.pendingAt = 0
		cmd := f.shared[fdGoByte]
		f.shared[fdGoByte] = 0
		f.command(cmd)
	}
	if f.diagEnd != 0 && now >= f.diagEnd {
		f.diagEnd = 0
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
	case fdCmdWaitInROM:
		f.waiting = true
		f.coldStart1 = false
	case fdCmdLoopInROM:
		f.looping = true
	case fdCmdCall:
		at := (uint16(f.shared[fdFunction]) | uint16(f.shared[fdDrive])<<8) & (floppySharedSize - 1)
		code := f.shared[at:min(int(at)+3+len(fdMacWorksWpRoutine), floppySharedSize)]
		page, readWp := uint8(fdIOPageLisa2), uint16(fdReadWpLisa2)
		if f.lisa.config.hasWidget() {
			page, readWp = fdIOPageLisa210, fdReadWpLisa210
		}
		switch {
		case len(code) < 3:
		case code[0] == fdJSR && uint16(code[1])|uint16(code[2])<<8 == readWp &&
			string(code[3:]) == fdMacWorksWpRoutine:
			result := uint8(0)
			if f.disk == nil || f.disk.readOnly {
				result = 0xff
			}
			f.shared[fdMacWorksWpResult] = result
			f.shared[fdMacWorksWpDone] = 0
		case code[2] != page:
		case code[0] == fdTakeRAM0 && code[1] == fdTakeRAM1:
			f.awayUntil = f.lisa.cycles + fdTakeRAMCycles
		case code[0] == fdDiagLow0 && code[1] == fdDiagLow1 && page == fdIOPageLisa210:
			f.diagLowUntil = f.lisa.cycles + fdDiagFirstLow
			f.diagHighUntil = f.diagLowUntil + fdDiagHigh
			f.diagEnd = f.diagHighUntil + fdDiagSecondLow
			f.shared[fdGoByte] = cmd
		}
	case fdCmdSeek:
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
		d.accesses++

	case fdFuncUnclamp:
		f.eject()

	case fdFuncVerify, fdFuncFormatTrack, fdFuncVerifyTrack, fdFuncClamp:
		// Nothing to do on an image
	}
	return 0
}

// insert puts a diskette in the drive, which tells the processor
// disketteSwapCycles is how long the next diskette of the queue takes to go
// in after an eject: two seconds
const disketteSwapCycles = 2 * CPUClockHz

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
	if len(f.queue) > 0 {
		f.nextAt = f.lisa.cycles + disketteSwapCycles
	}
}

// flush writes the diskette in the drive back to its file
func (f *floppyController) flush() error {
	if f.disk == nil {
		return nil
	}
	return f.disk.flush()
}
