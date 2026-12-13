package izlisa

import (
	"errors"
	"fmt"
	"os"

	"github.com/ivanizag/iz68000"
	"github.com/ivanizag/izlisa/component"
	izmac "github.com/ivanizag/izmac/component"
)

/*
The timing of the Lisa comes from one crystal: the 20.375MHz dot clock,
divided by four for the 5.09375MHz of the 68000. A line of the screen is 896
dots, 224 processor cycles, of which 720 dots are shown. A frame is 379
lines, 364 shown and 15 of vertical retrace: 84896 cycles, 60Hz.

The vertical retrace interrupt is raised as the retrace starts, if enabled,
and stays until it is disabled through the control latch.

The interrupt levels:

	7  NMI: power fail, memory errors, keyboard reset
	6  the SCC
	5  expansion slot 1
	4  expansion slot 2
	3  expansion slot 3
	2  the keyboard COPS VIA: keyboard, mouse, clock, power
	1  the vertical retrace, the floppy controller and the parallel port VIA
*/
const (
	CPUClockHz = 20_375_000 / 4

	cyclesPerLine  = 224
	linesPerFrame  = 379
	visibleLines   = ScreenHeight
	cyclesPerFrame = cyclesPerLine * linesPerFrame

	// machineCycle is the 800ns of a CPU and a video access to the memory,
	// in CPU cycles
	machineCycle = 4

	// viaCycleDivider is how many processor cycles make one of the VIAs:
	// they run on the E clock of the 68000, 500kHz (Hardware Manual,
	// signal E; the parallel card's manual says the same of the Lisa's).
	viaCycleDivider = 10

	// via2PortBDiskDiag is DSKDIAG, the floppy controller ready
	via2PortBDiskDiag = 1 << 6
)

// Lisa is the emulated machine
type Lisa struct {
	config *Configuration
	cpu    *iz68000.State
	mm     *memoryManager

	via1    *izmac.MOS6522 // the keyboard COPS
	via2    *izmac.MOS6522 // the parallel port
	scc     *component.SCC8530
	floppy  *floppyController
	profile *profile
	cops    *cops
	serial  *serialNumber
	speaker speaker

	contrast uint8

	cycles     uint64
	lineCycles uint64
	viaCycles  uint64
	line       int
	frames     uint64

	verticalRTPending bool
}

// NewLisa builds the machine from a configuration, downloading the default
// ROM if it is the one wanted and it is not there
func NewLisa(config *Configuration) (*Lisa, error) {
	if err := ensureRom(config.RomFile, os.Stdout); err != nil {
		return nil, err
	}
	rom, err := loadRom(config.RomFile)
	if err != nil {
		return nil, err
	}
	l := newLisa(config, rom)
	for _, filename := range config.Diskettes {
		d, err := loadDiskette(filename)
		if err != nil {
			return nil, err
		}
		// One drive: the first diskette goes in it
		l.floppy.insert(d)
		break
	}
	if err := l.floppy.loadPram(config.PramFile); err != nil {
		return nil, err
	}
	if config.Profile != "" {
		image, err := openProfile(config.Profile)
		if err != nil {
			return nil, err
		}
		l.profile.image = image
		l.updateParallelPort()
	}
	return l, nil
}

func newLisa(config *Configuration, rom []uint8) *Lisa {
	l := &Lisa{
		config: config,
		via1:   &izmac.MOS6522{},
		via2:   &izmac.MOS6522{},
		scc:    component.NewSCC8530(CPUClockHz),
		serial: defaultSerialNumber(),
	}
	l.speaker.lisa = l
	l.cops = newCops(l)
	l.floppy = newFloppyController(l)
	l.profile = newProfile(l)
	l.mm = newMemoryManager(l, rom, config.RamKb)
	l.cpu = iz68000.NewM68000(l.mm)
	l.cpu.SetTrace(config.Trace)
	l.reset()
	return l
}

// reset is the reset button, or the power coming on
func (l *Lisa) reset() {
	l.mm.reset()
	l.floppy.reset()
	l.resetDevices()
	l.verticalRTPending = false
	l.cpu.Reset()
}

// resetDevices is what the reset line does to the board
func (l *Lisa) resetDevices() {
	l.via1.Reset()
	l.via2.Reset()
	l.scc.Reset()
	l.cops.viaReset()
}

// RunFrames runs the machine for a number of frames as fast as it can
func (l *Lisa) RunFrames(frames uint64) {
	target := l.frames + frames
	for l.frames < target {
		l.step()
	}
}

func (l *Lisa) step() {
	before := l.cpu.GetCycles()
	l.cpu.ExecuteInstruction()
	if l.cpu.IsHalted() {
		// A double bus fault resets the Lisa, as the reset button does
		// (Boot ROM Manual, 2.1). The Office System restarts it so.
		l.reset()
	}
	// iz68000 can take its count back for the fetch from an odd address it
	// got from a vector: it charges the address error from the start of
	// the instruction before
	elapsed := uint64(0)
	if after := l.cpu.GetCycles(); after > before {
		elapsed = after - before
	}
	// The CPU and the video take turns on the memory, 400ns each: an
	// instruction takes a whole number of 800ns machine cycles, with wait
	// states if needed (Hardware Manual, 1.3), and at least one.
	elapsed = max(machineCycle, (elapsed+machineCycle-1)/machineCycle*machineCycle)
	l.cycles += elapsed
	l.scc.Tick(elapsed)

	l.viaCycles += elapsed
	if ticks := l.viaCycles / viaCycleDivider; ticks > 0 {
		l.viaCycles -= ticks * viaCycleDivider
		l.via1.Tick(ticks)
		l.via2.Tick(ticks)
	}
	l.speaker.add(elapsed)

	l.lineCycles += elapsed
	for l.lineCycles >= cyclesPerLine {
		l.lineCycles -= cyclesPerLine
		l.nextLine()
	}

	l.updateInterrupts()
}

func (l *Lisa) nextLine() {
	l.speaker.endLine()
	l.floppy.tick()
	l.profile.tick()
	l.updateParallelPort()
	l.cops.tick()
	l.line++
	if l.line == visibleLines && l.mm.verticalRTIntEnabled {
		l.verticalRTPending = true
	}
	if l.line == linesPerFrame {
		l.line = 0
		l.frames++
	}
}

func (l *Lisa) updateInterrupts() {
	level := uint8(0)
	switch {
	case l.mm.parityError:
		level = 7
	case l.scc.InterruptAsserted():
		level = 6
	case l.via1.InterruptAsserted():
		level = 2
	case l.verticalRTPending || l.via2.InterruptAsserted() || l.floppy.interruptAsserted():
		level = 1
	}
	l.cpu.SetIRQ(level)
}

// Summary describes the machine and where its processor is
func (l *Lisa) Summary() string {
	return fmt.Sprintf("Lisa 2/5, %vKb, frame %v, PC $%06x, setup %v, halted %v",
		l.config.RamKb, l.frames, l.cpu.GetPC(), l.mm.setup, l.cpu.IsHalted())
}

// Disasm disassembles count instructions from an address
func (l *Lisa) Disasm(address uint32, count int) string {
	s := ""
	for i := 0; i < count; i++ {
		text, next := l.cpu.DisasmInstruction(address)
		s += fmt.Sprintf("%06x: %v\n", address, text)
		address = next
	}
	return s
}

/*
updateParallelPort drives the inputs of the parallel port VIA: DSKDIAG from
the floppy controller, and OCD and BSY from the ProFile. BSY is also on CA1.
*/
func (l *Lisa) updateParallelPort() {
	input := uint8(0xff)
	if !l.floppy.alive() {
		input &^= via2PortBDiskDiag
	}
	input = l.profile.portB(input)
	l.via2.SetInputB(input)
	l.via2.SetCA1(input&via2PortBBusy != 0)
}

// InsertDiskette puts a diskette in the drive, if it is empty
func (l *Lisa) InsertDiskette(filename string) error {
	if l.floppy.disk != nil {
		return fmt.Errorf("there is a diskette in the drive")
	}
	d, err := loadDiskette(filename)
	if err != nil {
		return err
	}
	l.floppy.insert(d)
	return nil
}

// HasDiskette tells if there is a diskette in the drive
func (l *Lisa) HasDiskette() bool {
	return l.floppy.disk != nil
}

// Flush writes the diskette, the ProFile and the parameter memory back to
// their files
func (l *Lisa) Flush() error {
	return errors.Join(l.floppy.flush(), l.profile.flush(), l.floppy.savePram())
}

// KeyEvent is a key of the Lisa keyboard going down or up, by its keycode
func (l *Lisa) KeyEvent(code uint8, down bool) {
	l.cops.keyEvent(code, down)
}

// MouseMove moves the mouse by a number of its steps
func (l *Lisa) MouseMove(dx int, dy int) {
	l.cops.mouseMove(dx, dy)
}

// MouseButton presses or releases the mouse button
func (l *Lisa) MouseButton(down bool) {
	l.cops.mouseButton(down)
}

// Reset is the reset button on the back of the Lisa
func (l *Lisa) Reset() {
	l.reset()
}

// PowerKey presses the soft power switch
func (l *Lisa) PowerKey() {
	l.cops.powerKey()
}

// IsPoweredOff tells if the system has switched itself off
func (l *Lisa) IsPoweredOff() bool {
	return l.cops.poweredOff
}
