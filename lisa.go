package izlisa

import (
	"errors"
	"fmt"
	"os"

	"github.com/ivanizag/iz68000"
	"github.com/ivanizag/izlisa/component"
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

	// cyclesPerLine is a scan line of the Lisa, a time to count in: the
	// speaker's samples, the COPS's ready pulse. The video of each model
	// has its own lines, see video.go.
	cyclesPerLine = 224

	// machineCycle is the 800ns of a CPU and a video access to the memory,
	// in CPU cycles
	machineCycle = 4

	// viaCycleDivider is how many processor cycles make one of the VIAs:
	// they run on the E clock of the 68000, 500kHz (Hardware Manual,
	// signal E; the parallel card's manual says the same of the Lisa's).
	viaCycleDivider = 10

	// viaCycleDividerFast is the VIAs of the 2/10's I/O board, its "fast
	// timers", at 1.27MHz: LisaTest's copy of the I/O board check for the
	// 2/10 counts 2.25 times as many timer periods to a time as its copy for
	// the 2/5, for the same count; and LisaEm clocks them so. The processor
	// accesses them in step with that clock.
	viaCycleDividerFast = 4

	// via2PortBDiskDiag is DSKDIAG, the floppy controller ready
	via2PortBDiskDiag = 1 << 6
)

// Lisa is the emulated machine
type Lisa struct {
	config *Configuration
	cpu    *iz68000.State
	mm     *memoryManager

	via1   *component.MOS6522 // the keyboard COPS
	via2   *component.MOS6522 // the parallel port
	scc    *component.SCC8530
	floppy *floppyController
	cops   *cops

	// parallel is the built-in parallel port, and profile the ProFile on
	// it, there with no image when there is no drive
	parallel *parallelPort
	profile  *profile

	// cards are the cards in the three expansion slots, nil for none
	cards [slotCount]*parallelCard
	// hasCards is a card in any slot, to skip them all when there is none
	hasCards bool
	serial   *serialNumber
	speaker  speaker

	serialPorts    []*serialPort
	serialPrinters []*printer

	contrast uint8

	cycles     uint64
	lineCycles uint64
	viaCycles  uint64
	cardCycles uint64

	// viaDivider is viaCycleDivider, or viaCycleDividerFast on a 2/10
	viaDivider uint64
	line       int
	frames     uint64

	verticalRTPending bool

	video *videoTiming

	// memoryTestFrom and memoryTestTo are where the boot ROM's memory test
	// is, see memoryTest.go
	memoryTestFrom, memoryTestTo uint32
}

// NewLisa builds the machine from a configuration, downloading the default
// ROM if it is the one wanted and it is not there
func NewLisa(config *Configuration) (*Lisa, error) {
	if err := config.settle(); err != nil {
		return nil, err
	}
	if err := ensureRom(config.romFile(), os.Stdout); err != nil {
		return nil, err
	}
	rom, err := loadRom(config.romFile())
	if err != nil {
		return nil, err
	}
	l := newLisa(config, rom)
	if err := l.loadDiskettes(config.Diskettes); err != nil {
		return nil, err
	}
	if err := l.floppy.loadPram(config.PramFile); err != nil {
		return nil, err
	}
	if config.Profile != "" && config.ParallelPrinter != "" {
		return nil, fmt.Errorf("the built-in parallel port takes a ProFile or a printer, not both")
	}
	if config.ParallelPrinter != "" {
		if err := l.attachParallelDevice(l.parallel, "imagewriter:"+config.ParallelPrinter); err != nil {
			return nil, err
		}
	}
	if config.Profile != "" {
		image, err := openProfile(config.Profile, config.ProfileMb)
		if err != nil {
			return nil, err
		}
		l.profile.image = image
		l.parallel.update()
	}
	if config.Widget != "" {
		image, err := openWidget(config.Widget)
		if err != nil {
			return nil, err
		}
		l.profile.image = image
		l.parallel.update()
	}
	if err := l.attachSerialPorts(); err != nil {
		return nil, err
	}
	if err := l.insertCards(); err != nil {
		return nil, err
	}
	return l, nil
}

func newLisa(config *Configuration, rom []uint8) *Lisa {
	l := &Lisa{
		config: config,
		via1:   &component.MOS6522{},
		via2:   &component.MOS6522{},
		scc:    component.NewSCC8530(CPUClockHz),
		serial: defaultSerialNumber(),

		viaDivider: viaCycleDivider,
	}
	if digits, err := config.serialDigits(); err == nil {
		l.serial = serialNumberWith(digits)
	}
	if config.hasWidget() {
		l.viaDivider = viaCycleDividerFast
	}
	l.video = &lisaVideo
	if config.Model == ModelXL {
		l.video = &xlVideo
	}
	l.speaker.lisa = l
	configureSerialClocks(l.scc)
	l.cops = newCops(l)
	l.floppy = newFloppyController(l)
	l.parallel = newParallelPort(l, l.via2)
	l.parallel.otherInputs = l.floppyLines
	l.parallel.resetLine = l.cops.profileReset
	l.profile = newProfile(l.parallel)
	l.profile.widget = config.hasWidget()
	l.parallel.device = l.profile
	l.mm = newMemoryManager(l, rom, config.RamKb)
	l.memoryTestFrom, l.memoryTestTo = memoryTestIn(rom)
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
	for _, c := range l.cards {
		if c != nil {
			c.reset()
		}
	}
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
	l.mm.lastIO = noIO
	l.mm.viaSync = 0
	l.cpu.ExecuteInstruction()
	if l.cpu.IsHalted() {
		// A double bus fault resets the Lisa, as the reset button does
		// (Boot ROM Manual, 2.1). The Office System restarts it so.
		l.reset()
	}
	elapsed := l.cpu.GetCycles() - before
	// The CPU and the video take turns on the memory, 400ns each: an
	// instruction takes a whole number of 800ns machine cycles, with wait
	// states if needed (Hardware Manual, 1.3).
	elapsed = (elapsed + machineCycle - 1) / machineCycle * machineCycle
	elapsed += l.mm.stall
	l.mm.stall = 0
	if sync := l.mm.viaSync; sync != 0 {
		// The VIAs are 6800 peripherals: the 68000 accesses them in step with
		// their clock, the E clock but on the 2/10's I/O board, and the
		// access ends on one of its edges, every 10 cycles. The memory goes
		// on at the next machine cycle. LisaTest times the VIA's timers with
		// a loop that reads one, and wants 80 cycles from it, which would be
		// 76 out of step.
		end := l.cycles + elapsed
		end = (end + sync - 1) / sync * sync
		end = (end + machineCycle - 1) / machineCycle * machineCycle
		elapsed = end - l.cycles
	}
	l.cycles += elapsed
	l.scc.Tick(elapsed)

	l.viaCycles += elapsed
	if l.viaCycles >= l.viaDivider {
		ticks := l.viaCycles / l.viaDivider
		l.viaCycles -= ticks * l.viaDivider
		l.via1.Tick(ticks)
		l.via2.Tick(ticks)
	}
	// The cards' VIAs are on the E clock of the 68000, on every model
	if l.hasCards {
		l.cardCycles += elapsed
		if l.cardCycles >= viaCycleDivider {
			ticks := l.cardCycles / viaCycleDivider
			l.cardCycles -= ticks * viaCycleDivider
			for _, c := range l.cards {
				if c != nil {
					c.tickVias(ticks)
				}
			}
		}
	}
	l.speaker.add(elapsed)

	l.lineCycles += elapsed
	for l.lineCycles >= l.video.cyclesPerLine {
		l.lineCycles -= l.video.cyclesPerLine
		l.nextLine()
	}

	l.updateInterrupts()
}

func (l *Lisa) nextLine() {
	l.floppy.tick()
	l.parallel.tick()
	for _, c := range l.cards {
		if c != nil {
			c.tick()
		}
	}
	l.cops.tick()
	l.feedSerialPorts()
	l.line++
	if l.line == l.video.height && l.mm.verticalRTIntEnabled {
		l.verticalRTPending = true
	}
	if l.line == l.video.linesPerFrame {
		l.line = 0
		l.frames++
	}
}

/*
compositeSync is the CSYNC/ of the video state machine, which the status
register shows: the horizontal sync, inverted during the vertical one, as
composite syncs are. LisaTest counts its rising edges from a vertical retrace
to the next one, and wants one per line and one more where the vertical sync
ends: 380. The manual gives no widths: these fit in the blanking.
*/
func (l *Lisa) compositeSync() bool {
	v := l.video
	horizontal := l.lineCycles >= v.hsyncStart && l.lineCycles < v.hsyncEnd
	vertical := l.line >= v.height && l.line < v.height+v.vsyncLines
	return horizontal != vertical
}

func (l *Lisa) updateInterrupts() {
	level := uint8(0)
	switch {
	case l.mm.parityError || l.mm.softError:
		level = 7
	case l.scc.InterruptAsserted():
		level = 6
	case l.hasCards && l.cardInterrupt() != 0:
		level = l.cardInterrupt()
	case l.via1.InterruptAsserted():
		level = 2
	case l.verticalRTPending || l.via2.InterruptAsserted() || l.floppy.interruptAsserted():
		level = 1
	}
	l.cpu.SetIRQ(level)
}

// cardInterrupt is the highest level a card in a slot asks for, or zero
func (l *Lisa) cardInterrupt() uint8 {
	for _, c := range l.cards {
		if c != nil && c.interruptAsserted() {
			return c.interruptLevel()
		}
	}
	return 0
}

// Summary describes the machine and where its processor is
func (l *Lisa) Summary() string {
	return fmt.Sprintf("%v, %vKb, frame %v, PC $%06x, setup %v, halted %v",
		l.config.MachineName(), l.config.RamKb, l.frames, l.cpu.GetPC(), l.mm.setup, l.cpu.IsHalted())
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

// floppyLines puts DSKDIAG, the floppy controller ready, on the port B of the
// built-in parallel port
func (l *Lisa) floppyLines(input uint8) uint8 {
	if !l.floppy.alive() {
		input &^= via2PortBDiskDiag
	}
	return input
}

// loadDiskettes puts the first diskette in the drive, the only one, and the
// others in the queue, to go in each when the one before is ejected. They
// are all read now, to tell of an image that is no good at the start.
func (l *Lisa) loadDiskettes(filenames []string) error {
	for i, filename := range filenames {
		d, err := loadDiskette(filename)
		if err != nil {
			return err
		}
		if i == 0 {
			l.floppy.insert(d)
		} else {
			l.floppy.queue = append(l.floppy.queue, filename)
		}
	}
	return nil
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

// ClearDisketteQueue forgets the diskettes still waiting to go in, and tells
// how many there were
func (l *Lisa) ClearDisketteQueue() int {
	n := len(l.floppy.queue)
	l.floppy.queue = nil
	l.floppy.nextAt = 0
	return n
}

// NextDiskette is the file of the one that goes in when the one in the drive is
// ejected, empty with none waiting
func (l *Lisa) NextDiskette() string {
	if len(l.floppy.queue) == 0 {
		return ""
	}
	return l.floppy.queue[0]
}

// HasDiskette tells if there is a diskette in the drive
func (l *Lisa) HasDiskette() bool {
	return l.floppy.disk != nil
}

// Flush writes the diskette, the ProFile and the parameter memory back to
// their files
func (l *Lisa) Flush() error {
	errs := []error{l.floppy.flush(), l.parallel.flush(), l.floppy.savePram()}
	for _, c := range l.cards {
		if c != nil {
			errs = append(errs, c.flush())
		}
	}
	return errors.Join(errs...)
}

// Close writes back as Flush does, and lets go of the host side of the
// serial ports
func (l *Lisa) Close() error {
	return errors.Join(l.Flush(), l.closeSerialPorts())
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

/*
PowerKeyEvery is after how many frames to press the power switch again while the
Lisa is not off. Nobody may be listening the first time: while the system loads
it is lost, and to the boot ROM it is any other key, that opens its Startup From
menu. MacWorks takes 235 frames to switch off, and another press meanwhile has it
begin again.
*/
const PowerKeyEvery = 300

// PowerKey presses the soft power switch
func (l *Lisa) PowerKey() {
	l.cops.powerKey()
}

/*
DiskAccesses counts the blocks read and written on the disks, the hard disks
and the diskette in the drive. A diskette takes its count with it when it
goes, so only a change in it tells anything: that the disks are in use.
*/
func (l *Lisa) DiskAccesses() uint64 {
	return l.FloppyAccesses() + l.HardDiskAccesses()
}

// FloppyAccesses counts the blocks read and written, and the formats, of the
// diskette in the drive: another diskette has another count
func (l *Lisa) FloppyAccesses() uint64 {
	if l.floppy.disk == nil {
		return 0
	}
	return l.floppy.disk.accesses
}

// HardDiskAccesses counts the blocks read and written on the hard disks: the
// ProFile or Widget, and the ProFiles on cards
func (l *Lisa) HardDiskAccesses() uint64 {
	var n uint64
	for _, image := range l.hardDisks() {
		n += image.accesses
	}
	return n
}

// HardDiskAccessesOf is HardDiskAccesses for the hard disk of a file alone
func (l *Lisa) HardDiskAccessesOf(filename string) uint64 {
	for _, image := range l.hardDisks() {
		if image.filename == filename {
			return image.accesses
		}
	}
	return 0
}

// hardDisks are the images of the hard disks, first the one inside or on the
// built-in port
func (l *Lisa) hardDisks() []*blockImage {
	var images []*blockImage
	if l.profile.image != nil {
		images = append(images, l.profile.image)
	}
	for _, c := range l.cards {
		if c == nil {
			continue
		}
		for _, port := range c.ports {
			if p, ok := port.device.(*profile); ok && p.image != nil {
				images = append(images, p.image)
			}
		}
	}
	return images
}

// IsPoweredOff tells if the system has switched itself off
func (l *Lisa) IsPoweredOff() bool {
	return l.cops.poweredOff
}
