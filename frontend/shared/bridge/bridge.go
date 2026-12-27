/*
Package bridge is the Lisa as the frontends with an application around it see
it: the one for Android, and the one for the desktop.

The one for Android is Kotlin and reaches Go through gomobile, which only takes a
few types across: strings, numbers, booleans, slices of bytes and pointers to
structs of the same. What izlisa offers in others is put in those here. What a
touch means and what the screen looks like are the application's.

It has nothing of Android in it, so that it is built and tested on any host.
It follows the bridge of izmac's application for Android.
*/
package bridge

import (
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/audio"
	"github.com/ivanizag/izlisa/frontend/shared/hand"
	"github.com/ivanizag/izlisa/frontend/shared/lisalayout"
	"github.com/ivanizag/izlisa/frontend/shared/typist"
)

const (
	// SampleRate is the rate ReadSound gives the samples at
	SampleRate = 48000

	// soundQueueSamples is how much of the sound of the machine is held, a
	// quarter of a second, as in lisaebiten
	soundQueueSamples = izlisa.SoundSampleRateHz / 4

	bytesPerSample = 4

	// frameTime is a frame of the Lisa, 60 a second
	frameTime = time.Second / 60

	// lateFrames is how much the machine catches up after a pause of the
	// telephone; what is over that is lost
	lateFrames = 6

	// fullSpeedBudget is how long it runs without letting anybody else at
	// it, at full speed
	fullSpeedBudget = 5 * time.Millisecond

	// switchOffDelay is how long the screen stays once the Lisa is off, and
	// shutDownTimeout how long the system has to shut down when it is told
	switchOffDelay  = 2 * time.Second
	shutDownTimeout = 20 * time.Second

	// lightTime is how long the light of a disk stays on after an access: a
	// block takes a millisecond or so, too short to be seen
	lightTime = 100 * time.Millisecond

	// doubleClickTime is how long after a click there may be another
	doubleClickTime = 700 * time.Millisecond

	// betweenJobs is how many turns without paper in the printer there are
	// between a job and the next, a minute of them. Those of a pause are none.
	betweenJobs = 60 * 60
)

// home is the folder given to SetUp, as it was given
var home string

/*
SetUp says where the application keeps its files, where izlisa looks for its
ROM and leaves the pages it prints, and what time zone it is in, which Go has
no way to know on Android. It goes before anything else.
*/
func SetUp(folder string, timeZone string) error {
	if err := os.Chdir(folder); err != nil {
		return err
	}
	home = folder
	zone, err := time.LoadLocation(timeZone)
	if err != nil {
		// The clock is off by some hours, which is no reason not to start
		return nil
	}
	time.Local = zone
	return nil
}

/*
Machine is a Lisa that is on. It runs in a goroutine of its own, a frame at a
time, and mutex is held for each: everything done to the Lisa is done between
two frames.
*/
type Machine struct {
	mutex sync.Mutex
	// wake is told when suspended or ended change
	wake  *sync.Cond
	lisa  *izlisa.Lisa
	hand  *hand.Hand
	paste *typist.Typist
	// down are the keys held, by code
	down map[uint8]bool

	suspended   bool
	suspendedAt time.Time
	// saved is that all is written of a machine that is suspended
	saved     bool
	fullSpeed bool
	// pressed is the button of the mouse, and pressedAt when it last changed
	pressed   bool
	pressedAt time.Time
	ended     bool
	stopped   chan struct{}

	// shutDownAt is when it was told to switch off, and offAt when it was
	// first seen to be off
	shutDownAt time.Time
	offAt      time.Time
	// pressedFor is how many frames ago the power switch was last pressed
	pressedFor int

	// stateFile is where the state is left when it is suspended, to go on in
	// another run of the application; wentOn, whether this one did, and
	// startNote why it did not if there was one
	stateFile string
	wentOn    bool
	startNote string

	floppyLight, hardDiskLight light

	// hardDisks are the images of the hard disks, and hardDiskLights the light
	// of each
	hardDisks      []string
	hardDiskLights []light

	// job is when what is being printed was begun, and idle for how many turns
	// of run there has been no page in the printer
	job  time.Time
	idle int

	keyboard      string
	keys          []lisalayout.Key
	width, height int

	// pixels are the last screen drawn
	screen sync.Mutex
	pixels []uint8

	stream  *audio.Stream
	samples []float32
}

// light is the light of the disks of a kind
type light struct {
	accesses uint64
	until    time.Time
}

func (l *light) update(accesses uint64, now time.Time) {
	// It goes down when a diskette is ejected, which is no access
	if accesses > l.accesses {
		l.until = now.Add(lightTime)
	}
	l.accesses = accesses
}

func newMachine(lisa *izlisa.Lisa, hardDisks []string) *Machine {
	m := &Machine{
		lisa:      lisa,
		hand:      hand.New(lisa),
		paste:     &typist.Typist{},
		down:      map[uint8]bool{},
		stopped:   make(chan struct{}),
		hardDisks: hardDisks,

		hardDiskLights: make([]light, len(hardDisks)),

		keyboard: lisa.Keyboard(),
		keys:     lisalayout.ForKeyboard(lisa.Keyboard()),
		stream:   audio.NewStream(izlisa.SoundSampleRateHz, SampleRate, soundQueueSamples),
	}
	m.wake = sync.NewCond(&m.mutex)
	m.width, m.height = lisa.ScreenSize()
	m.pixels = make([]uint8, m.width*m.height*4)
	m.draw()
	lisa.SetAudioSink(m)
	go m.run()
	return m
}

func (m *Machine) run() {
	defer close(m.stopped)
	next := time.Now()
	for {
		m.mutex.Lock()
		for m.suspended && !m.ended {
			m.wake.Wait()
		}
		if m.ended {
			m.mutex.Unlock()
			return
		}
		if m.hurries() {
			start := time.Now()
			for m.hurries() && time.Since(start) < fullSpeedBudget {
				m.frame()
			}
			next = time.Now()
		} else {
			m.frame()
			next = next.Add(frameTime)
		}
		now := time.Now()
		m.floppyLight.update(m.lisa.FloppyAccesses(), now)
		m.hardDiskLight.update(m.lisa.HardDiskAccesses(), now)
		for i, file := range m.hardDisks {
			m.hardDiskLights[i].update(m.lisa.HardDiskAccessesOf(file), now)
		}
		m.draw()
		m.watchPrinter(now)
		m.mutex.Unlock()

		if late := time.Since(next); late > lateFrames*frameTime {
			next = time.Now()
		} else {
			time.Sleep(-late)
		}
	}
}

func (m *Machine) frame() {
	m.hand.Frame()
	if m.paste.Left() > 0 {
		m.paste.Frame()
	}
	m.lisa.RunFrames(1)
	if !m.shutDownAt.IsZero() && !m.lisa.IsPoweredOff() {
		m.pressedFor++
		if m.pressedFor >= izlisa.PowerKeyEvery {
			m.pressPower()
		}
	}
}

// hurries tells if it goes as fast as it can: when it is asked to, and while
// there is nothing to do but wait, as in lisaebiten
func (m *Machine) hurries() bool {
	return m.fullSpeed && !m.isHandled(time.Now()) || m.paste.Left() > 0 || m.lisa.TestingMemory() ||
		!m.shutDownAt.IsZero() && !m.lisa.IsPoweredOff()
}

/*
isHandled tells that somebody has a key or the button down, or has just clicked.
The Lisa measures those with its own clock: at full speed a key would repeat
dozens of times before it is let go, and no click would be a double one.
*/
func (m *Machine) isHandled(now time.Time) bool {
	return m.pressed || m.holdsKeys() || now.Sub(m.pressedAt) < doubleClickTime
}

// holdsKeys tells if there are keys down. Alpha Lock is a lock, and nobody is
// holding it.
func (m *Machine) holdsKeys() bool {
	held := len(m.down)
	if m.down[lisalayout.Codes["AlphaLock"]] {
		held--
	}
	return held > 0
}

// watchPrinter tells one job from the next, by the time with no paper between
// them: the pages of one follow each other
func (m *Machine) watchPrinter(now time.Time) {
	if !m.lisa.Printing() {
		m.idle++
		return
	}
	if m.job.IsZero() || m.idle > betweenJobs {
		m.job = now
	}
	m.idle = 0
}

// PrintJob is when what is being printed, or was the last, was begun, in
// milliseconds since 1970, or 0
func (m *Machine) PrintJob() int64 {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if m.job.IsZero() {
		return 0
	}
	return m.job.UnixMilli()
}

func (m *Machine) draw() {
	m.screen.Lock()
	defer m.screen.Unlock()
	m.lisa.DrawScreen(m.pixels)
}

// do does something to the Lisa between two frames, unless it has ended
func (m *Machine) do(action func()) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if !m.ended {
		action()
	}
}

// Stop ends the machine, as pulling the plug does, with its disks written
// back and the page in the printer finished
func (m *Machine) Stop() error {
	if !m.end() {
		return nil
	}
	return errors.Join(m.lisa.Close(), m.forgetState())
}

// PutAside suspends the machine and lets go of it, for another to be started:
// the next Start of its setup goes on from there. If it can not be saved it is
// left as it is.
func (m *Machine) PutAside() error {
	was := m.IsSuspended()
	if err := m.Suspend(); err != nil {
		if !was {
			m.Resume()
		}
		return err
	}
	// All is written by now, and a page half printed goes on in the state
	m.end()
	return nil
}

// end stops running the machine for good, and tells whether it was still on
func (m *Machine) end() bool {
	m.mutex.Lock()
	wasOn := !m.ended
	m.ended = true
	m.wake.Broadcast()
	m.mutex.Unlock()
	<-m.stopped
	return wasOn
}

func (m *Machine) forgetState() error {
	if err := os.Remove(m.stateFile); err != nil && !errors.Is(err, os.ErrNotExist) && m.stateFile != "" {
		return err
	}
	return nil
}

/*
Suspend stops the machine where it is and writes back its disks and its state,
before the application leaves the screen: Android ends what is in the background
whenever it wants the memory, and says nothing. The next Start of the same setup
goes on from there.
*/
func (m *Machine) Suspend() error {
	var err error
	m.do(func() {
		if !m.suspended {
			m.suspended = true
			m.suspendedAt = time.Now()
			m.letGoOfMouse()
			m.releaseKeys()
		}
		// It may not have been possible the last time
		if !m.saved {
			err = m.save()
			m.saved = err == nil
		}
	})
	return err
}

// save writes the disks and the state, which go together
func (m *Machine) save() error {
	if err := m.lisa.Flush(); err != nil || m.stateFile == "" {
		return err
	}
	if m.lisa.IsPoweredOff() {
		return m.forgetState()
	}
	return m.lisa.SaveStateFile(m.stateFile)
}

// IsSuspended tells that Suspend stopped it, and that Resume has not been called
func (m *Machine) IsSuspended() bool {
	is := false
	m.do(func() { is = m.suspended })
	return is
}

/*
Checkpoint saves as Suspend does, and the machine goes on: if the application
does not get to end as it should, that is where it goes on from. It tells whether
it was a good moment: not with a key or the button down, nor in the middle of a
paste or of the use of a disk, nor when it is suspended or switching off.
*/
func (m *Machine) Checkpoint() (bool, error) {
	done := false
	var err error
	m.do(func() {
		now := time.Now()
		if m.suspended || !m.shutDownAt.IsZero() || m.lisa.IsPoweredOff() ||
			m.isHandled(now) || m.paste.Left() > 0 ||
			now.Before(m.floppyLight.until) || now.Before(m.hardDiskLight.until) {
			return
		}
		done, err = true, m.save()
	})
	return done, err
}

// Flush writes the disks, for Stop not to find that it can not when it is late
func (m *Machine) Flush() error {
	var err error
	m.do(func() { err = m.lisa.Flush() })
	return err
}

// Discard is Stop when nothing can be written: the disks and the state are left
// as they were the last time they could
func (m *Machine) Discard() {
	if m.end() {
		m.lisa.Close()
	}
}

// Resume lets a machine that was suspended go on
func (m *Machine) Resume() {
	m.do(func() {
		if m.suspended {
			m.lisa.AdvanceClock(time.Since(m.suspendedAt))
		}
		m.suspended, m.saved = false, false
		m.wake.Broadcast()
	})
}

// WentOn tells that it was not started, but went on from where it was suspended
func (m *Machine) WentOn() bool {
	return m.wentOn
}

// StartNote is why it could not go on from where it was suspended, and started
// from the beginning; empty if there is nothing to tell
func (m *Machine) StartNote() string {
	return m.startNote
}

// ShutDown presses the power switch, for as many times as it takes for the
// system to be there: it saves its work and switches off, which SwitchedOff tells
func (m *Machine) ShutDown() {
	m.do(func() {
		m.paste.Stop()
		m.saved = false
		if m.shutDownAt.IsZero() {
			m.shutDownAt = time.Now()
			m.pressPower()
		}
	})
}

func (m *Machine) pressPower() {
	m.pressedFor = 0
	m.lisa.PowerKey()
}

/*
IsShuttingDown tells that ShutDown was called, and that the system is at it. It
is no longer when it has taken too long: it may have asked something, that has
to be answered, or there may be no system to do it. ShutDown can be called again.
*/
func (m *Machine) IsShuttingDown() bool {
	is := false
	m.do(func() {
		if !m.lisa.IsPoweredOff() && time.Since(m.shutDownAt) > shutDownTimeout {
			m.shutDownAt = time.Time{}
		}
		is = !m.shutDownAt.IsZero()
	})
	return is
}

/*
SwitchedOff tells that the Lisa has switched itself off, and that its last
screen has been there for long enough to be seen.
*/
func (m *Machine) SwitchedOff() bool {
	is := false
	m.do(func() {
		if m.lisa.IsPoweredOff() {
			if m.offAt.IsZero() {
				m.offAt = time.Now()
			}
			is = time.Since(m.offAt) >= switchOffDelay
			return
		}
		m.offAt = time.Time{}
	})
	return is
}

// IsOff tells that the Lisa has switched itself off, just now or long ago
func (m *Machine) IsOff() bool {
	is := false
	m.do(func() { is = m.lisa.IsPoweredOff() })
	return is
}

// SetFullSpeed goes between the speed of the real machine and as fast as the
// telephone can
func (m *Machine) SetFullSpeed(fullSpeed bool) {
	m.do(func() { m.fullSpeed = fullSpeed })
}

// Width is the width of the screen
func (m *Machine) Width() int { return m.width }

// Height is the height of the screen
func (m *Machine) Height() int { return m.height }

// PixelHeight is how tall a pixel of the screen is, for one of width 1: those
// of the Lisa are taller than wide, and those of the Macintosh XL square
func (m *Machine) PixelHeight() float64 {
	if m.lisa.SquarePixels() {
		return 1
	}
	return 1.5
}

// ReadScreen fills a buffer with the screen, four bytes to a pixel: red,
// green, blue and alpha
func (m *Machine) ReadScreen(pixels []byte) {
	m.screen.Lock()
	defer m.screen.Unlock()
	copy(pixels, m.pixels)
}

// PushSample takes a sample from the machine. It is the izlisa.AudioSink.
func (m *Machine) PushSample(sample float32) {
	m.stream.Push(sample)
}

// ReadSound fills a buffer with the sound, one channel of float32 samples in
// little endian at SampleRate
func (m *Machine) ReadSound(buffer []byte) {
	wanted := len(buffer) / bytesPerSample
	if cap(m.samples) < wanted {
		m.samples = make([]float32, wanted)
	}
	m.samples = m.samples[:wanted]
	m.stream.Read(m.samples)

	for i, sample := range m.samples {
		bits := math.Float32bits(sample)
		buffer[i*bytesPerSample] = byte(bits)
		buffer[i*bytesPerSample+1] = byte(bits >> 8)
		buffer[i*bytesPerSample+2] = byte(bits >> 16)
		buffer[i*bytesPerSample+3] = byte(bits >> 24)
	}
}

// FloppyLight tells if the diskette is in use
func (m *Machine) FloppyLight() bool {
	is := false
	m.do(func() { is = time.Now().Before(m.floppyLight.until) })
	return is
}

// HardDiskLight tells if a hard disk is in use
func (m *Machine) HardDiskLight() bool {
	is := false
	m.do(func() { is = time.Now().Before(m.hardDiskLight.until) })
	return is
}

// HardDiskLightOf tells if the hard disk of a file is in use
func (m *Machine) HardDiskLightOf(file string) bool {
	is := false
	m.do(func() {
		if i := slices.Index(m.hardDisks, file); i >= 0 {
			is = time.Now().Before(m.hardDiskLights[i].until)
		}
	})
	return is
}

// IsPlaced tells whether the pointer goes where it is put, with Point, or can
// only be pushed, with Push, see the hand package
func (m *Machine) IsPlaced() bool {
	is := false
	m.do(func() { is = m.hand.Points() })
	return is
}

// PointerX is the column the pointer is on, or -1 if it can't be told
func (m *Machine) PointerX() int {
	x := -1
	m.do(func() {
		if at, _, ok := m.lisa.Pointer(); ok {
			x = at
		}
	})
	return x
}

// PointerY is the line the pointer is on, or -1 if it can't be told
func (m *Machine) PointerY() int {
	y := -1
	m.do(func() {
		if _, at, ok := m.lisa.Pointer(); ok {
			y = at
		}
	})
	return y
}

// Point takes the pointer to a pixel of the screen
func (m *Machine) Point(x int, y int) {
	m.do(func() { m.hand.Point(x, y) })
}

// Push moves the pointer by some pixels
func (m *Machine) Push(dx int, dy int) {
	m.do(func() { m.hand.Push(dx, dy) })
}

// Button presses the button of the mouse and lets it go, once the pointer is
// where it was told to be
func (m *Machine) Button(pressed bool) {
	m.do(func() {
		m.pressed, m.pressedAt = pressed, time.Now()
		m.hand.Button(pressed)
	})
}

// LetGoOfMouse lets go of the button at once
func (m *Machine) LetGoOfMouse() {
	m.do(m.letGoOfMouse)
}

func (m *Machine) letGoOfMouse() {
	m.pressed = false
	m.hand.LetGo()
}

// PutKey presses or lets go of a key, by its name in lisalayout. The keys do
// nothing during a paste, which they would mix with.
func (m *Machine) PutKey(name string, down bool) {
	code, known := lisalayout.Codes[name]
	if !known {
		return
	}
	m.do(func() {
		if m.down[code] == down || down && m.paste.Left() > 0 {
			return
		}
		m.putKey(code, down)
	})
}

func (m *Machine) putKey(code uint8, down bool) {
	m.saved = false
	m.lisa.KeyEvent(code, down)
	if down {
		m.down[code] = true
	} else {
		delete(m.down, code)
	}
}

func (m *Machine) releaseKeys() {
	for code := range m.down {
		// Alpha Lock is a lock, and nobody is holding it
		if code != lisalayout.Codes["AlphaLock"] {
			m.putKey(code, false)
		}
	}
}

// Paste types a text on the keyboard of the Lisa, and returns the characters
// left out of it, those that no key types
func (m *Machine) Paste(text string) string {
	var missing []rune
	m.do(func() {
		m.paste.Stop()
		// The keys held would change what is typed, and Alpha Lock its case
		for code := range m.down {
			m.putKey(code, false)
		}
		m.paste, missing = typist.New(m.lisa, m.keyboard, text)
	})
	return string(missing)
}

// PasteLeft is how many characters are still to be typed
func (m *Machine) PasteLeft() int {
	left := 0
	m.do(func() { left = m.paste.Left() })
	return left
}

// StopPaste leaves the rest of a paste
func (m *Machine) StopPaste() {
	m.do(func() { m.paste.Stop() })
}

// Copy is the text on the Clipboard of the Office System
func (m *Machine) Copy() (string, error) {
	text, err := "", errors.New("the Lisa is off")
	m.do(func() { text, err = m.lisa.ClipboardText() })
	return text, err
}

// Diskette is the path of the diskette in the drive, or nothing
func (m *Machine) Diskette() string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.lisa.DisketteFile()
}

// Uses tells whether an image is a hard disk of the Lisa or is in its drive,
// so that it is not put in twice nor deleted from under it
func (m *Machine) Uses(filename string) bool {
	for _, disk := range m.hardDisks {
		if disk == filename {
			return true
		}
	}
	return filename != "" && (m.Diskette() == filename || m.NextDiskette() == filename)
}

// NextDiskette is the path of the one that goes in when the one in the drive is
// ejected, or nothing. Once it has gone in there is none.
func (m *Machine) NextDiskette() string {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.lisa.NextDiskette()
}

// Insert puts a diskette in the drive, which has to be empty: the Lisa has no
// button to take one out, and ejects it itself
func (m *Machine) Insert(filename string) error {
	if m.Diskette() != "" {
		return errors.New("there is a diskette in the drive, and the Lisa has to eject it first")
	}
	info, err := izlisa.ExamineDisk(filename)
	if err != nil {
		return err
	}
	if !info.Diskette {
		return fmt.Errorf("%v is not a diskette", filepath.Base(filename))
	}
	m.do(func() {
		m.saved = false
		err = m.lisa.InsertDiskette(filename)
	})
	return err
}
