package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/claim"
	"github.com/ivanizag/izlisa/frontend/shared/lisalayout"
	"github.com/ivanizag/izlisa/frontend/shared/version"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

/*
The Lisa in a window.

The pixels of the Lisa are taller than wide, 2 to 3: each is drawn as 2 by 3
pixels of the window, which keeps them sharp and the screen in proportion.
The Office System moves its pointer the same 2 to 3, so the movement of the
host's pointer is halved both ways to come out right on the screen.

The emulation runs a Lisa frame each ebiten update, and both are 60 a second.
Full speed runs as many frames as fit in the time of one.
*/

const (

	// fullSpeedBudget is the time an update has for frames at full speed
	fullSpeedBudget = 14 * time.Millisecond

	// switchOffDelay is how long the window stays once the Lisa is off
	switchOffDelay = 2 * time.Second

	// closingTimeout is how long the system has to shut down after the
	// window is closed, before the window goes anyway
	closingTimeout = 30 * time.Second
	// shutdownDim is how bright the screen is drawn while the system shuts
	// down after the window is closed
	shutdownDim = 0.4
)

// The values of -mouse
const (
	mouseCapture = "capture"
	mouseFollow  = "follow"
)

type game struct {
	l        *izlisa.Lisa
	model    string
	pix      []uint8
	screen   *ebiten.Image
	keyboard *ebitenKeyboard
	mouse    *ebitenMouse
	diagram  *keyboardDiagram
	leds     *diskLeds
	paste    *paster
	copier   *copier

	// the screen of the model, and the pixels of the window for each of it
	screenWidth, screenHeight int
	pixelWidth, pixelHeight   int

	fullSpeed bool
	paused    bool
	// noAccel keeps the boot ROM's memory test, a paste and the shutdown
	// for a closed window at the speed of a Lisa
	noAccel bool

	// offAt is when the Lisa was seen switched off; closingAt when the
	// window was closed and the power switch pressed for it
	offAt     time.Time
	closingAt time.Time
	// pressedFor is how many frames ago the power switch was last pressed to
	// close
	pressedFor int
	// signals are Control-C on the terminal, which is as closing the window
	signals chan os.Signal

	frames      uint64
	speedFrames uint64
	speedSince  time.Time
	speed       float64

	// claims keep the disks to this izlisa, and hard are its hard disks
	claims *claim.Claims
	hard   []string
}

func (g *game) Update() error {
	if g.done() {
		return ebiten.Termination
	}

	g.functionKeys()
	g.paste.update()
	g.copier.update()
	if !g.paste.typing() {
		// The keys of a person would mix with the ones of the paste
		g.keyboard.update()
		g.diagram.update()
	}
	g.mouse.update(g.paused)

	g.dropped()

	if !g.paused {
		g.run()
	}
	g.leds.update()
	g.l.DrawScreen(g.pix)
	g.screen.WritePixels(g.pix)
	ebiten.SetWindowTitle(g.title())
	return nil
}

func (g *game) run() {
	if !g.atFullSpeed() {
		g.runFrame()
	} else {
		start := time.Now()
		for time.Since(start) < fullSpeedBudget && g.atFullSpeed() {
			g.runFrame()
		}
	}

	if g.speedSince.IsZero() {
		g.speedSince = time.Now()
	}
	if elapsed := time.Since(g.speedSince); elapsed >= time.Second {
		g.speed = float64(g.frames-g.speedFrames) / elapsed.Seconds() / 60
		g.speedFrames = g.frames
		g.speedSince = time.Now()
	}
}

func (g *game) runFrame() {
	g.paste.frame()
	g.mouse.frame()
	g.l.RunFrames(1)
	g.frames++
	if !g.closingAt.IsZero() && !g.l.IsPoweredOff() {
		if g.pressedFor++; g.pressedFor >= izlisa.PowerKeyEvery {
			g.pressedFor = 0
			g.l.PowerKey()
		}
	}
}

/*
atFullSpeed tells if the Lisa runs as fast as it can: with F5, and, unless
-noaccel, while the boot ROM tests the memory, some 20 seconds of waiting at
every start, while a paste is typed, and while the system shuts down for the
closed window, to be over soon.
*/
func (g *game) atFullSpeed() bool {
	if g.fullSpeed {
		return true
	}
	return !g.noAccel && (!g.closingAt.IsZero() || g.l.TestingMemory() || g.paste.typing())
}

/*
done tells when to close. Closing the window presses the power switch, as
turning off a Lisa is done, and waits for the system to save its work and
switch off; a second close, or too long a wait, closes at once. A Lisa that
has switched itself off closes the window after a moment.
*/
func (g *game) done() bool {
	if ebiten.IsWindowBeingClosed() || g.interrupted() {
		if !g.closingAt.IsZero() || g.l.IsPoweredOff() {
			return true
		}
		g.closingAt = time.Now()
		g.paused = false
		g.paste.stop()
		g.l.PowerKey()
	}
	if !g.closingAt.IsZero() && time.Since(g.closingAt) > closingTimeout {
		return true
	}

	if !g.l.IsPoweredOff() {
		g.offAt = time.Time{}
		return false
	}
	if g.offAt.IsZero() {
		g.offAt = time.Now()
	}
	return time.Since(g.offAt) >= switchOffDelay
}

// interrupted tells of a Control-C on the terminal, once for each
func (g *game) interrupted() bool {
	select {
	case <-g.signals:
		if g.closingAt.IsZero() && !g.l.IsPoweredOff() {
			fmt.Fprintln(os.Stderr, "\nTurning the Lisa off. Control-C again stops it at once.")
		}
		return true
	default:
		return false
	}
}

func (g *game) functionKeys() {
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl)
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyF1):
		g.paste.stop()
		g.l.PowerKey()
	case inpututil.IsKeyJustPressed(ebiten.KeyF2) && ctrl:
		g.paste.stop()
		g.l.Reset()
	case inpututil.IsKeyJustPressed(ebiten.KeyF8):
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			g.copier.copy()
		} else {
			g.paste.toggle()
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyEscape):
		g.paste.stop()
	case inpututil.IsKeyJustPressed(ebiten.KeyF9):
		g.diagram.toggle()
	case inpututil.IsKeyJustPressed(ebiten.KeyF5):
		g.fullSpeed = !g.fullSpeed
	case inpututil.IsKeyJustPressed(ebiten.KeyPause):
		g.paused = !g.paused
	case inpututil.IsKeyJustPressed(ebiten.KeyF12):
		g.saveScreen()
	}
}

// dropped puts a diskette image dropped on the window in the drive
func (g *game) dropped() {
	filename, ok := pathOfDropped(ebiten.DroppedFiles())
	if !ok {
		return
	}
	if g.l.HasDiskette() {
		fmt.Printf("%v not inserted: there is a diskette in the drive\n", filename)
		return
	}
	if g.claims != nil {
		if err := g.claims.Take(filename); err != nil {
			fmt.Printf("Not inserted: %v\n", err)
			return
		}
	}
	if err := g.l.InsertDiskette(filename); err != nil {
		fmt.Printf("%v not inserted: %v\n", filename, err)
		return
	}
	fmt.Printf("%v inserted\n", filename)
	// A diskette put in by hand takes over from the ones the command line
	// queued
	if n := g.l.ClearDisketteQueue(); n > 0 {
		fmt.Printf("%v queued diskettes forgotten\n", n)
	}
	if g.claims != nil {
		// The ones that have come out are for anybody
		g.claims.Keep(append(slices.Clone(g.hard), filename)...)
	}
}

func (g *game) saveScreen() {
	filename := fmt.Sprintf("izlisa-%v.png", time.Now().Format("20060102-150405"))
	img := &image.RGBA{
		Pix:    g.pix,
		Stride: g.screenWidth * 4,
		Rect:   image.Rect(0, 0, g.screenWidth, g.screenHeight),
	}
	f, err := os.Create(filename)
	if err == nil {
		err = png.Encode(f, img)
		f.Close()
	}
	if err != nil {
		fmt.Printf("The screen was not saved: %v\n", err)
		return
	}
	fmt.Printf("The screen is in %v (%vx%v, not stretched)\n", filename, g.screenWidth, g.screenHeight)
}

func (g *game) title() string {
	title := "izlisa - " + g.model
	switch {
	case g.paused:
		return title + " - PAUSED"
	case !g.closingAt.IsZero():
		return title + " - shutting down"
	case g.paste.typing():
		return title + fmt.Sprintf(" - pasting, %v characters left, Esc stops", g.paste.left())
	}
	// speed is in real Lisas: as the emulated cycles a second, in MHz
	if notice := g.copier.notice(); notice != "" {
		return title + " - " + notice
	}
	title += fmt.Sprintf(" - %.2f MHz", g.speed*izlisa.CPUClockHz/1e6)
	if g.fullSpeed {
		title += " full speed"
	}
	if hint := g.mouse.hint(); hint != "" {
		title += " - " + hint
	}
	return title
}

func (g *game) Draw(dst *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(g.pixelWidth), float64(g.pixelHeight))
	if !g.closingAt.IsZero() {
		// Dimmed while the system shuts down for the closed window
		op.ColorScale.Scale(shutdownDim, shutdownDim, shutdownDim, 1)
	}
	dst.DrawImage(g.screen, op)
	g.leds.draw(dst)
	g.diagram.draw(dst)
}

func (g *game) Layout(int, int) (int, int) {
	return g.layoutWidth(), g.layoutHeight() + g.diagram.visibleHeight()
}

func (g *game) layoutWidth() int  { return g.screenWidth * g.pixelWidth }
func (g *game) layoutHeight() int { return g.screenHeight * g.pixelHeight }

/*
pixelSize is how many pixels of the window a pixel of the Lisa takes: 2 wide
and 3 high, as the Lisa's are taller than wide, or 2 by 2 for the square ones
of the Macintosh XL.
*/
func pixelSize(l *izlisa.Lisa) (int, int) {
	if l.SquarePixels() {
		return 2, 2
	}
	return 2, 3
}

const help = `
      F1: The power switch: on the Office System, shuts down
 Ctrl-F2: Reset
      F8: Type the text of the clipboard on the Lisa; again, or Esc, to stop
      Shift F8: Copy the text of the Lisa's Clipboard, of the Office System, to the clipboard
      F9: Show or hide the keyboard under the screen, to click its keys
      F5: Full speed on and off
     F12: Save the screen to a PNG file
   Pause: Stop the Lisa and let it go again

Click on the window to use the mouse, right click to get the pointer back.
Alt and the Windows/Super key are the Apple key, Control is Option.
Drop a diskette image on the window to insert it.
Closing the window turns the Lisa off as the power switch does: the Office
System saves its work first. Close it again to stop at once. Control-C here does
the same.
`

func main() {
	if err := run(); err != nil {
		if err == flag.ErrHelp {
			os.Exit(0)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	config := izlisa.NewConfiguration()
	fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	config.AddFlags(fs)
	noAccel := fs.Bool("noaccel", false,
		"run the boot ROM's memory test, a paste and the shutdown for a closed window at the speed of a Lisa, not at full speed")
	noLeds := fs.Bool("noleds", false,
		"don't show the lights of the disks in use on the bottom left of the screen")
	mouse := fs.String("mouse", mouseCapture,
		"how the mouse is used: capture, that a click gives to the Lisa and a right click gives back, or follow, with the pointer of the Lisa where the one of the computer is")
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if *showVersion {
		fmt.Println("izlisa", version.String())
		return nil
	}
	if *mouse != mouseCapture && *mouse != mouseFollow {
		return fmt.Errorf("-mouse is %v or %v, not %q", mouseCapture, mouseFollow, *mouse)
	}
	if err := config.AddFiles(fs.Args()); err != nil {
		return err
	}
	if err := config.Validate(); err != nil {
		return err
	}

	// Without a place for the claims there is nobody to share the disks with
	claims, err := claim.New()
	if err == nil {
		if err := claims.Take(config.DiskFiles()...); err != nil {
			return err
		}
	} else {
		claims = nil
	}

	l, err := izlisa.NewLisa(config)
	if err != nil {
		return err
	}
	fmt.Println("izlisa", version.String())
	fmt.Print(help)

	g := &game{
		l:        l,
		model:    config.MachineName(),
		keyboard: newEbitenKeyboard(l),
		noAccel:  *noAccel,
		claims:   claims,
		hard:     config.HardDiskFiles(),
	}
	g.screenWidth, g.screenHeight = l.ScreenSize()
	g.pixelWidth, g.pixelHeight = pixelSize(l)
	g.pix = make([]uint8, g.screenWidth*g.screenHeight*4)
	g.screen = ebiten.NewImage(g.screenWidth, g.screenHeight)
	g.mouse = newEbitenMouse(l, g.pixelWidth, g.pixelHeight, g.layoutHeight(), *mouse == mouseFollow)
	if g.diagram, err = newKeyboardDiagram(l, g.keyboard,
		lisalayout.ForKeyboard(config.Keyboard), g.layoutHeight(), g.layoutWidth()); err != nil {
		return err
	}

	g.copier = &copier{l: l}
	g.paste = &paster{l: l, layout: config.Keyboard, keyboard: g.keyboard, diagram: g.diagram}
	g.leds = newDiskLeds(l, g.layoutHeight(), !*noLeds)

	sound, err := newEbitenAudio(l)
	if err != nil {
		return err
	}
	sound.start()

	width, height := windowSize(g.layoutWidth(), g.layoutHeight())
	ebiten.SetWindowSize(width, height)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	ebiten.SetWindowTitle(g.title())

	g.signals = make(chan os.Signal, 2)
	signal.Notify(g.signals, os.Interrupt, syscall.SIGTERM)

	runErr := ebiten.RunGame(g)
	if err := l.Close(); err != nil {
		return err
	}
	return runErr
}

// windowSize is the layout, made smaller to fit the monitor if needed
func windowSize(width int, height int) (int, int) {
	mw, mh := ebiten.Monitor().Size()
	if mw == 0 || mh == 0 {
		return width, height
	}
	scale := min(1, 0.9*float64(mw)/float64(width), 0.85*float64(mh)/float64(height))
	return int(float64(width) * scale), int(float64(height) * scale)
}

/*
pathOfDropped finds the path of a file dropped on the window. Ebiten hands the
files over as a file system, and the diskette needs its path to be written
back: it is what the file was opened as. Nil, nothing dropped, is the case on
almost every frame.
*/
func pathOfDropped(dropped fs.FS) (string, bool) {
	if dropped == nil {
		return "", false
	}
	entries, err := fs.ReadDir(dropped, ".")
	if err != nil {
		return "", false
	}
	for _, entry := range entries {
		file, err := dropped.Open(entry.Name())
		if err != nil {
			continue
		}
		real, ok := file.(*os.File)
		name := ""
		if ok {
			name = real.Name()
		}
		file.Close()
		if ok {
			return name, true
		}
	}
	return "", false
}
