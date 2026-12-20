package izlisa

import (
	"github.com/ivanizag/iz68000"
	"github.com/ivanizag/izlisa/component"
)

/*
The address decoding of the Lisa. Every access of the processor goes through
the MMU, see mmu.go, except in setup mode.

The setup mode is on at power on and whenever the system writes $FCE010. It
is meant to load the MMU registers before anything is mapped. In it, the
address bit 14 decides:

  - bit 14 set: the access goes through the MMU, as normal. That is how the
    ROM reaches the I/O space at $FCxxxx while the setup bit is on, and how a
    program running from RAM keeps running.
  - bit 14 clear and bit 15 clear: the boot ROM, whatever the segment. This
    is how the processor finds its reset vectors at address 0.
  - bit 14 clear and bit 15 set: the MMU registers of the segment in the
    bits 23 to 17, in the context the SEG bits select.

With the setup bit off, the ROM is reached through a segment of the special
I/O space, the segment 127 at $FE0000 on the boot ROM's map.

The physical RAM fills the 2Mb physical space from the 1Mb boundary outwards,
half below and half above: 1Mb is at $080000-$17FFFF. The screen is 32Kb of
it, where the video latch points.

The I/O space, by its offset in the segment that maps it, $FC0000 on the
boot ROM's map:

	$0000-$BFFF  the three expansion slots, 16Kb each
	$C000-$C7FF  the RAM shared with the 6504 of the floppy controller, odd bytes
	$D01C        the contrast latch
	$D200-$D3FF  the SCC, channel B control at $D241: the address lines A11 to
	             A9 at 001 select it (Lisa Hardware Manual, 6.4.1), the map
	             of chapter 2 gives the whole $D000-$D3FF. The Office System
	             writes the contrast with a MOVE.L, whose last two bytes, at
	             $D01E and $D01F, would reach the SCC from $D000.
	$D800-$DBFF  the VIA of the parallel port, at $D901, a register every 8 bytes
	$DC00-$DFFF  the VIA of the keyboard COPS, at $DD81, a register every 2 bytes
	$E000-$E01F  the control latches of the processor board, see controlLatch
	$E800        the video address latch
	$F000        the memory error address latch
	$F800        the status register, at $F801
*/

const (
	ioSlotsEnd     = 0xc000
	ioFloppyBase   = 0xc000
	ioFloppyEnd    = 0xc800
	ioSccBase      = 0xd200
	ioSccEnd       = 0xd400
	ioContrast     = 0xd01c
	ioVia2Base     = 0xd800
	ioVia2End      = 0xdc00
	ioVia1Base     = 0xdc00
	ioVia1End      = 0xe000
	ioLatchesBase  = 0xe000
	ioLatchesEnd   = 0xe020
	ioVideoLatch   = 0xe800
	ioMemoryError  = 0xf000
	ioStatus       = 0xf800
	ioStatusEnd    = 0x1_0000
	unmappedValue  = 0xff
	setupMapped    = 1 << 14
	setupRegisters = 1 << 15

	// The status register is active low: a bit clear is a condition on
	statusSoftError  = 1 << 0
	statusHardError  = 1 << 1
	statusVerticalRT = 1 << 2
	statusBusTimeout = 1 << 3
	statusVideo      = 1 << 4
	statusCSync      = 1 << 5

	// A bus timeout comes after 30 to 300 microseconds with no answer
	// (Hardware Manual, 4.7.5), and LisaTest measures it to be in that
	// window. 64 microseconds of the CPU clock.
	busTimeoutCycles = 326

	// noIO is no access to the I/O space yet in the instruction
	noIO = 0xffff_ffff
)

// memoryManager decodes the address space. It implements iz68000.Memory and
// iz68000.Bus, the latter to refuse the accesses the MMU does not allow.
type memoryManager struct {
	lisa *Lisa

	rom []uint8
	ram []uint8 // the whole 2Mb physical space

	// ramStart and ramEnd are where the RAM fitted is in the physical space
	ramStart uint32
	ramEnd   uint32

	mmu   mmu
	setup bool
	seg1  bool
	seg2  bool

	// videoLatch selects the 32Kb page of the physical space shown
	videoLatch uint8

	// The bits of the control latch. DIAG1 and DIAG2 force a soft and a hard
	// error on a write, and DIAG2 also writes the wrong parity: the boot ROM
	// and LisaTest test the error logic with them. A soft error comes only
	// from them, as the memory has parity and no ECC.
	diag1, diag2         bool
	softErrorsEnabled    bool
	hardErrorsEnabled    bool
	verticalRTIntEnabled bool

	// badParity are the physical bytes written with the wrong parity, and
	// parityError and errorAddress the hard error latched by reading one.
	// lastRAM is the address of the last memory cycle, which the error
	// latch follows until an error stops it.
	badParity   map[uint32]bool
	parityError bool
	softError   bool
	lastRAM     uint32

	// busTimeout is the bit of the status register, until the error latch
	// is read. stall are the cycles the processor waited on the bus,
	// which the machine counts after the instruction. lastIO is the last
	// byte of the I/O space the instruction accessed, to tell the second
	// byte of a word from a new bus cycle.
	busTimeout bool
	stall      uint64
	lastIO     uint32

	// viaSync is the clock, in processor cycles, of the VIA the
	// instruction accessed, which the processor does in step with; 0 for
	// none. See Lisa.step
	viaSync      uint64
	errorAddress uint32
}

func newMemoryManager(lisa *Lisa, rom []uint8, ramKb int) *memoryManager {
	ramSize := uint32(ramKb) * 1024
	mm := &memoryManager{
		lisa:     lisa,
		rom:      rom,
		ram:      make([]uint8, physicalMask+1),
		ramStart: 0x10_0000 - ramSize/2,
		ramEnd:   0x10_0000 + ramSize/2,

		badParity: make(map[uint32]bool),
	}
	mm.reset()
	return mm
}

func (mm *memoryManager) reset() {
	mm.setup = true
	mm.seg1 = false
	mm.seg2 = false
	mm.verticalRTIntEnabled = false
}

func (mm *memoryManager) context(fc iz68000.FunctionCode) int {
	if fc.IsSupervisor() {
		return 0
	}
	return mm.selectedContext()
}

func (mm *memoryManager) selectedContext() int {
	context := 0
	if mm.seg1 {
		context |= 1
	}
	if mm.seg2 {
		context |= 2
	}
	return context
}

// ReadBus is how the processor reads, see iz68000.Bus
func (mm *memoryManager) ReadBus(fc iz68000.FunctionCode, address uint32) (uint8, bool) {
	return mm.access(fc, address&0xff_ffff, false, 0)
}

// WriteBus is how the processor writes, see iz68000.Bus
func (mm *memoryManager) WriteBus(fc iz68000.FunctionCode, address uint32, value uint8) bool {
	_, ok := mm.access(fc, address&0xff_ffff, true, value)
	if ok && (mm.diag1 || mm.diag2) {
		mm.forceErrors()
	}
	return ok
}

/*
ReadBusWord and WriteBusWord take a word of the RAM in one access, see
iz68000.WordBus: the two bytes are on the same page, so one translation serves
both. Anything else, or a word the parity logic has to see, goes through the
byte accesses.
*/
func (mm *memoryManager) ReadBusWord(fc iz68000.FunctionCode, address uint32) (uint16, bool) {
	at, ok := mm.plainRAM(fc, address&0xff_ffff, false)
	if !ok {
		return 0, false
	}
	mm.lastRAM = at + 1
	return uint16(mm.ram[at])<<8 | uint16(mm.ram[at+1]), true
}

func (mm *memoryManager) WriteBusWord(fc iz68000.FunctionCode, address uint32, value uint16) bool {
	if mm.diag1 || mm.diag2 {
		return false
	}
	at, ok := mm.plainRAM(fc, address&0xff_ffff, true)
	if !ok {
		return false
	}
	mm.lastRAM = at + 1
	mm.ram[at] = uint8(value >> 8)
	mm.ram[at+1] = uint8(value)
	return true
}

// plainRAM is the physical address of a word of fitted RAM with no parity
// errors to keep track of, or false
func (mm *memoryManager) plainRAM(fc iz68000.FunctionCode, address uint32, write bool) (uint32, bool) {
	if (mm.setup && address&setupMapped == 0) || len(mm.badParity) != 0 {
		return 0, false
	}
	kind, at := mm.mmu.translate(mm.context(fc), address, write)
	if kind != targetRAM || at < mm.ramStart || at+1 >= mm.ramEnd {
		return 0, false
	}
	return at, true
}

func (mm *memoryManager) access(fc iz68000.FunctionCode, address uint32, write bool, value uint8) (uint8, bool) {
	if mm.setup && address&setupMapped == 0 {
		if address&setupRegisters == 0 {
			return mm.rom[address&(romSize-1)], true
		}
		return mm.accessRegister(address, write, value), true
	}

	kind, at := mm.mmu.translate(mm.context(fc), address, write)
	switch kind {
	case targetRAM:
		if at < mm.ramStart || at >= mm.ramEnd {
			// Nothing drives the bus. TODO: does the hardware time out?
			return unmappedValue, true
		}
		mm.lastRAM = at
		if write {
			mm.ram[at] = value
			mm.writeParity(at)
			return 0, true
		}
		mm.checkParity(at)
		return mm.ram[at], true

	case targetIO:
		if at&0xffff < ioSlotsEnd {
			return mm.accessSlot(at&0xffff, write, value)
		}
		// An I/O cycle takes a whole machine cycle more than one to the
		// memory. LisaTest times a frame with a loop that reads the
		// status register, and wants it so.
		if address&1 == 0 || mm.lastIO != address-1 {
			mm.stall += machineCycle
		}
		mm.lastIO = address
		offset := at & 0xffff
		if offset >= ioFloppyBase && offset < ioFloppyEnd && mm.lisa.floppy.away() {
			// The 6504 has its RAM: nothing answers
			mm.busTimeout = true
			mm.stall += busTimeoutCycles
			return 0, false
		}
		if offset >= ioVia2Base && offset < ioVia1End {
			mm.viaSync = mm.lisa.viaDivider
		}
		return mm.accessIO(offset, write, value), true

	case targetSpecial:
		if address&setupRegisters == 0 {
			if write {
				return 0, true
			}
			return mm.rom[at&(romSize-1)], true
		}
		// The serial number, on the bit 15 of the words. See serial.go.
		if !write && address&1 == 0 {
			if mm.lisa.serial.nextBit() {
				return 0x80, true
			}
			return 0, true
		}
		return unmappedValue, true

	default:
		return 0, false
	}
}

// accessSlot is an access to the space of the expansion slots
func (mm *memoryManager) accessSlot(offset uint32, write bool, value uint8) (uint8, bool) {
	card := mm.lisa.cards[offset/slotSize]
	if card == nil {
		// Empty slots: no card answers, and the bus times out. The ROM
		// finds the cards by the bus error, as does the system.
		mm.busTimeout = true
		mm.stall += busTimeoutCycles
		return 0, false
	}
	offset &= slotSize - 1
	mm.stall += machineCycle
	if card.isVia(offset) {
		mm.viaSync = viaCycleDivider
	}
	return card.access(offset, write, value), true
}

// accessRegister is a byte of an MMU register: the even address is the high
// byte of the twelve bits, the odd one the low byte
func (mm *memoryManager) accessRegister(address uint32, write bool, value uint8) uint8 {
	context := mm.selectedContext()
	current := mm.mmu.readRegister(context, address)
	if !write {
		if address&1 == 0 {
			return uint8(current >> 8)
		}
		return uint8(current)
	}
	if address&1 == 0 {
		current = current&0x00ff | uint16(value)<<8
	} else {
		current = current&0xff00 | uint16(value)
	}
	mm.mmu.writeRegister(context, address, current)
	return 0
}

func (mm *memoryManager) accessIO(offset uint32, write bool, value uint8) uint8 {
	l := mm.lisa
	switch {
	case offset >= ioFloppyBase && offset < ioFloppyEnd:
		return l.floppy.access(offset-ioFloppyBase, write, value)

	case offset == ioContrast || offset == ioContrast+1:
		if write {
			l.contrast = value
		}
		return unmappedValue

	case offset >= ioSccBase && offset < ioSccEnd:
		// B control +0, A control +2, B data +4, A data +6, odd bytes.
		// The chip is on the low byte of the bus: a word access is one
		// access to it, with the odd byte, and the Office System writes
		// the data register so. The even byte reaches nothing.
		if offset&1 == 0 {
			return unmappedValue
		}
		channel := component.ChannelB
		if offset&0x2 != 0 {
			channel = component.ChannelA
		}
		control := offset&0x4 == 0
		if write {
			l.scc.Write(channel, control, value)
			return 0
		}
		return l.scc.Read(channel, control)

	case offset >= ioVia2Base && offset < ioVia2End:
		reg := uint8(offset>>3) & 0xf
		if write {
			l.parallel.write(reg, value)
			return 0
		}
		return l.parallel.read(reg)

	case offset >= ioVia1Base && offset < ioVia1End:
		reg := uint8(offset>>1) & 0xf
		if write {
			l.via1.Write(reg, value)
			l.cops.viaWrite(reg, value)
			return 0
		}
		if reg == 0 {
			l.cops.updatePortB()
		}
		return l.via1.Read(reg)

	case offset >= ioLatchesBase && offset < ioLatchesEnd:
		mm.controlLatch(offset)
		return unmappedValue

	case offset&0xf800 == ioVideoLatch:
		if write {
			mm.videoLatch = value
		}
		return mm.videoLatch

	case offset&0xf800 == ioMemoryError:
		// The bits 6 to 20 of the physical address of the error, on the bits
		// 1 to 15. The bit 0 is clear for an error on a processor cycle,
		// and set for one on a video cycle, which are not emulated.
		latch := uint16(mm.errorAddress>>5) &^ 1
		mm.busTimeout = false
		if offset&1 == 0 {
			return uint8(latch >> 8)
		}
		return uint8(latch)

	case offset >= ioStatus && offset < ioStatusEnd:
		return mm.status()
	}
	return unmappedValue
}

/*
controlLatch flips a bit of the control latch of the processor board. Any
access, a read as well as a write, does it: the address tells which bit and
whether to set or reset it. The bit 1 of the address is the value and the
bits 4 to 2 the bit:

	$E000/2  DIAG1             $E010/2  SETUP, the other way round:
	$E004/6  DIAG2                      $E010 turns it on, $E012 off
	$E008/A  SEG1              $E014/6  soft memory error detection
	$E00C/E  SEG2              $E018/A  vertical retrace interrupt
	                           $E01C/E  hard memory error detection

The manual has SETUP like the rest; the boot ROM is what is followed.
*/
func (mm *memoryManager) controlLatch(offset uint32) {
	set := offset&0x2 != 0
	switch (offset >> 2) & 0x7 {
	case 0:
		mm.diag1 = set
	case 1:
		mm.diag2 = set
	case 2:
		mm.seg1 = set
	case 3:
		mm.seg2 = set
	case 4:
		mm.setup = !set
	case 5:
		mm.softErrorsEnabled = set
		if !set {
			mm.softError = false
			mm.lisa.updateInterrupts()
		}
	case 6:
		mm.lisa.serial.restart()
		mm.verticalRTIntEnabled = set
		if !set {
			mm.lisa.verticalRTPending = false
		}
		mm.lisa.updateInterrupts()
	case 7:
		mm.hardErrorsEnabled = set
		if !set {
			mm.parityError = false
			mm.lisa.updateInterrupts()
		}
	}
}

/*
The parity. Only the wrong parity the processor writes on purpose, with
DIAG2 set, is emulated: a byte so written raises a hard memory error when it
is read with the detection enabled. The error is an NMI, the bit 1 of the
status register and the address in the memory error latch, and it lasts
until the detection is disabled.
*/
func (mm *memoryManager) writeParity(at uint32) {
	if mm.diag2 {
		mm.badParity[at] = true
	} else if len(mm.badParity) != 0 {
		delete(mm.badParity, at)
	}
}

func (mm *memoryManager) checkParity(at uint32) {
	if len(mm.badParity) == 0 || !mm.badParity[at] || !mm.hardErrorsEnabled || mm.parityError {
		return
	}
	mm.latchError()
	mm.parityError = true
	mm.lisa.updateInterrupts()
}

/*
forceErrors is DIAG1 and DIAG2 on a write cycle, to memory or not: each forces
its error when its detection is on (Hardware Manual, 4.7.2). LisaTest tests
the error logic so: CLR.B on the address that turns the detection on reads it
first, which turns it on, and then writes, which raises the error.
*/
func (mm *memoryManager) forceErrors() {
	soft := mm.diag1 && mm.softErrorsEnabled && !mm.softError
	hard := mm.diag2 && mm.hardErrorsEnabled && !mm.parityError
	if !soft && !hard {
		return
	}
	mm.latchError()
	mm.softError = mm.softError || soft
	mm.parityError = mm.parityError || hard
	mm.lisa.updateInterrupts()
}

// latchError stops the error latch on the last memory cycle, unless an
// error stopped it before
func (mm *memoryManager) latchError() {
	if !mm.softError && !mm.parityError {
		mm.errorAddress = mm.lastRAM
	}
}

/*
status is the status register. Its bits are active low:

	0  soft memory error
	1  hard memory error, parity
	2  vertical retrace interrupt pending
	3  bus timeout, until the memory error latch is read
	4  the video data, a black pixel, see videoData
	5  composite sync, see compositeSync
	6  inverse video
*/
func (mm *memoryManager) status() uint8 {
	value := uint8(0xff)
	if mm.softError {
		value &^= statusSoftError
	}
	if mm.parityError {
		value &^= statusHardError
	}
	if mm.busTimeout {
		value &^= statusBusTimeout
	}
	if mm.lisa.videoData() {
		value &^= statusVideo
	}
	if mm.lisa.compositeSync() {
		value &^= statusCSync
	}
	if mm.lisa.verticalRTPending {
		value &^= statusVerticalRT
	}
	return value
}

// Peek reads without side effects, for the disassembler and the tools. It
// goes through the supervisor map, with the setup mode as it is.
func (mm *memoryManager) Peek(address uint32) uint8 {
	address &= 0xff_ffff
	if mm.setup && address&setupMapped == 0 {
		if address&setupRegisters == 0 {
			return mm.rom[address&(romSize-1)]
		}
		return 0
	}
	kind, at := mm.mmu.translate(0, address, false)
	switch kind {
	case targetRAM:
		return mm.ram[at]
	case targetSpecial:
		if address&setupRegisters == 0 {
			return mm.rom[at&(romSize-1)]
		}
	}
	return unmappedValue
}

// PeekCode is Peek, see iz68000.Memory
func (mm *memoryManager) PeekCode(address uint32) uint8 {
	return mm.Peek(address)
}

// Poke writes RAM only, for the tools
func (mm *memoryManager) Poke(address uint32, value uint8) {
	kind, at := mm.mmu.translate(0, address&0xff_ffff, true)
	if kind == targetRAM {
		mm.ram[at] = value
	}
}

// ResetDevices is the RESET instruction asserting the reset line
func (mm *memoryManager) ResetDevices() {
	mm.lisa.resetDevices()
}
