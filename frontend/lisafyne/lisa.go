package main

import (
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

/*
lisaView is what the window has with a Lisa on. The keys and the mouse are the
Lisa's in it, so what is of the application goes on the function keys, the same
ones as in the simple frontend.
*/
type lisaView struct {
	d      *desk
	window fyne.Window // that of the desk
	setup  library.Setup

	// These are nil until it has started
	m        *bridge.Machine
	screen   *screen
	keyboard *keyboard
	speaker  *speaker

	bar     *statusBar
	content *fyne.Container
	notice  *widget.Label

	fullSpeed, paused bool
	offering          bool
	altDown           bool
	// asking is that there is a dialog over it
	asking bool
	// stuck is that it can not be turned off, as its disks can not be written
	stuck bool
	// saveAt is when it is to be saved, without stopping it, and saving is that
	// it is being done
	saveAt time.Time
	saving bool

	menu                                       *fyne.MainMenu
	pasteItem, fullItem, keyboardItem          *fyne.MenuItem
	speedItem, pauseItem, insertItem, turnItem *fyne.MenuItem

	// restarting is that it is to be on again once it is off, and quitting that
	// the application ends then
	restarting, quitting bool

	stop chan struct{}
}

func newLisaView(d *desk, setup library.Setup) *lisaView {
	w := &lisaView{d: d, setup: setup, window: d.window}
	w.fullSpeed = setup.FullSpeed
	w.bar = newStatusBar()
	w.notice = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{})
	w.notice.Wrapping = fyne.TextWrapWord
	w.makeMenu()
	w.window.SetTitle(setup.Name)
	w.arrange()
	return w
}

// arrange puts in the window what there is to show
func (w *lisaView) arrange() { w.arrangeAs(w.window.FullScreen()) }

func (w *lisaView) arrangeAs(full bool) {
	var middle fyne.CanvasObject = container.NewCenter(container.NewGridWrap(fyne.NewSize(420, 200), w.notice))
	var keys fyne.CanvasObject
	if w.screen != nil {
		middle = w.screen
		if w.d.showsKeyboard() {
			keys = w.keyboard
		}
	}
	black := canvas.NewRectangle(color.Black)
	if full {
		// The bar has nothing but the lights, on a corner of the screen
		lights := container.NewVBox(layout.NewSpacer(), container.NewHBox(w.bar.lights()))
		w.window.SetContent(container.NewStack(black, container.NewBorder(nil, keys, nil, nil, middle), lights))
	} else {
		bottom := container.NewVBox(w.bar.object)
		if keys != nil {
			bottom = container.NewVBox(keys, w.bar.object)
		}
		w.window.SetContent(container.NewBorder(nil, bottom, nil, nil, container.NewStack(black, middle)))
	}
	w.focus()
}

func (w *lisaView) focus() {
	if w.screen != nil && w.window.Canvas().Overlays().Top() == nil {
		w.window.Canvas().Focus(w.screen)
	}
}

// The menu

// key is a shortcut that is a function key: it is shown on the menu, and
// onKey does it, as Fyne does not without a Control or an Alt
func key(name fyne.KeyName, modifier fyne.KeyModifier) fyne.Shortcut {
	return &desktop.CustomShortcut{KeyName: name, Modifier: modifier}
}

func item(label string, shortcut fyne.Shortcut, action func()) *fyne.MenuItem {
	is := fyne.NewMenuItem(label, action)
	is.Shortcut = shortcut
	return is
}

func (w *lisaView) makeMenu() {
	at := func() fyne.Window { return w.window }
	w.insertItem = item("Insert a diskette…", key(fyne.KeyF2, 0), unlessAsking(at, w.insert))
	w.turnItem = item("Turn off", key(fyne.KeyF1, 0), unlessAsking(at, w.askToTurnOff))
	w.speedItem = item("Full speed", key(fyne.KeyF5, 0), w.toggleSpeed)
	w.pauseItem = fyne.NewMenuItem("Pause", w.togglePause)
	w.pasteItem = item("Paste as typing", key(fyne.KeyF8, 0), w.paste)
	w.fullItem = item("Full screen", key(fyne.KeyF11, 0), w.toggleFullScreen)
	w.keyboardItem = item("Keyboard of the Lisa", key(fyne.KeyF9, 0), w.toggleKeyboard)
	w.keyboardItem.Checked = w.d.showsKeyboard()
	w.speedItem.Checked = w.fullSpeed

	copyItem := item("Copy from the Lisa's Clipboard", key(fyne.KeyF8, fyne.KeyModifierShift), w.copy)
	copyItem.Disabled = w.setup.IsMac()

	size := func(label string, points float32) *fyne.MenuItem {
		return fyne.NewMenuItem(label, func() { w.sizeTo(points) })
	}
	w.menu = fyne.NewMainMenu(
		w.d.fileMenu(false),
		fyne.NewMenu("Lisa",
			w.insertItem,
			fyne.NewMenuItem("Insert a new blank diskette…", unlessAsking(at, func() { w.withEmptyDrive(w.insertBlank) })),
			fyne.NewMenuItem("Download a diskette…", unlessAsking(at, func() { w.withEmptyDrive(w.insertDownloaded) })),
			fyne.NewMenuItemSeparator(),
			w.speedItem, w.pauseItem,
			fyne.NewMenuItemSeparator(),
			item("Settings…", key(fyne.KeyF4, 0), unlessAsking(at, w.showSettings)),
			fyne.NewMenuItem("Restart…", unlessAsking(at, w.askToRestart)), w.turnItem,
		),
		fyne.NewMenu("Edit",
			w.pasteItem,
			copyItem,
			fyne.NewMenuItemSeparator(),
			item("Save a screenshot", key(fyne.KeyF12, 0), w.saveScreenshot),
		),
		fyne.NewMenu("View",
			w.fullItem, w.keyboardItem,
			fyne.NewMenuItemSeparator(),
			size("Normal size", 1), size("Half as big again", 1.5), size("Double size", 2),
		),
		w.d.helpMenu(at),
	)
	if !w.window.FullScreen() {
		w.window.SetMainMenu(w.menu)
	}
}

func (w *lisaView) check(item *fyne.MenuItem, checked bool) {
	if item.Checked != checked {
		item.Checked = checked
		w.menu.Refresh()
	}
}

// Starting

// start waits for the Lisa that the library has on its way
func (w *lisaView) start(run func() (*bridge.Machine, error)) {
	text := "Starting…"
	if !bridge.HasROM(w.setup.Model) {
		text += "\n\nThe first time, its boot ROM is downloaded from Bitsavers."
	}
	w.notice.SetText(text)
	go func() {
		m, err := run()
		fyne.Do(w.d.unlessEnded(func() {
			w.d.lib.Started(m)
			if err != nil {
				w.didNotStart(err)
			} else {
				w.started(m)
			}
		}))
	}()
}

func (w *lisaView) didNotStart(err error) {
	w.close()
	d := w.d
	question := newBox(short(w.setup.Name)+" did not start", wrapped(sentence(err)), d.window)
	latest := func() library.Setup {
		if setup, there := d.lib.Setup(w.setup.ID); there {
			return setup
		}
		return w.setup
	}
	question.answers(
		newButton("Close", question.Hide),
		newButton("Settings…", func() { question.Hide(); d.showSettings(latest(), false) }),
		primary("Try again", func() { question.Hide(); d.turnOn(latest()) }),
	)
	question.Resize(fyne.NewSize(480, 200))
	question.Show()
}

func (w *lisaView) started(m *bridge.Machine) {
	w.m, w.paused = m, false
	w.screen, w.keyboard, w.speaker = newScreen(m), newKeyboard(m), newSpeaker(m)
	w.screen.onKey, w.screen.onLeft = w.onKey, w.focusLost
	w.bar.say("")
	w.bar.hard.SetText("Hard disk")
	if len(w.setup.HardDisks) == 0 {
		w.bar.hard.SetText("No hard disk")
	}
	w.arrange()
	w.stop, w.stuck, w.saveAt = make(chan struct{}), false, time.Now().Add(saveEvery)
	go w.run(w.stop)
}

// run draws the screen, 60 times a second
func (w *lisaView) run(stop chan struct{}) {
	ticker := time.NewTicker(time.Second / 60)
	defer ticker.Stop()
	frame := w.d.unlessEnded(w.frame)
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			fyne.DoAndWait(frame)
		}
	}
}

func (w *lisaView) frame() {
	if w.m == nil {
		return
	}
	w.screen.refreshPicture(false)
	w.watchFocus()

	shutting := w.m.IsShuttingDown()
	dim := 0.0
	if shutting || w.paused {
		dim = 0.5
	}
	if w.screen.image.Translucency != dim {
		w.screen.image.Translucency = dim
		w.screen.image.Refresh()
	}
	left := w.m.PasteLeft()
	w.check(w.pasteItem, left > 0)
	state := ""
	switch {
	case shutting:
		state = "Switching off…"
		if w.quitting {
			state += " Close the window again to stop it at once"
		}
	case w.paused:
		state = "Paused"
	case left > 0:
		state = fmt.Sprintf("Typing, %v characters to go. Esc stops it", left)
	case w.fullSpeed:
		state = fullSpeedState
	}
	diskette := "No diskette"
	if file := w.m.Diskette(); file != "" {
		diskette = library.NameOf(file)
	}
	w.d.lib.LookAtDrive()
	w.bar.update(w.m.FloppyLight(), w.m.HardDiskLight(), diskette, state)

	if w.offering && !shutting {
		// It was told to switch off, and has not in a while
		w.offering = false
		if !w.m.SwitchedOff() {
			w.staysOn()
		}
	}
	if w.m.SwitchedOff() && !w.stuck {
		w.off()
	} else if time.Now().After(w.saveAt) && !w.saving {
		w.save()
	}
}

// saveEvery is how often the disks are written without stopping the Lisa, and
// saveRetry how long it waits when it is busy
const (
	saveEvery = time.Minute
	saveRetry = time.Second
)

// save writes the disks, in case izlisa does not get to end as it should
func (w *lisaView) save() {
	w.saveAt = time.Now().Add(saveEvery)
	w.saving = true
	m := w.m
	go func() {
		done, err := m.Checkpoint()
		fyne.Do(w.d.unlessEnded(func() {
			w.saving = false
			if !done {
				w.saveAt = time.Now().Add(saveRetry)
			}
			if err != nil {
				w.bar.say("The disks could not be written: " + err.Error())
			}
		}))
	}()
}

/*
watchFocus keeps the keyboard with the Lisa: nothing else in the window wants it
but the dialogs. Fyne opens the menu with Alt alone, which is the Apple key of
the Lisa and has to be its own.
*/
func (w *lisaView) watchFocus() {
	c := w.window.Canvas()
	focused := c.Focused()
	w.keyboard.touched = false
	// A dialog gets the keys and says nothing, and nobody would tell of the ones
	// that are let go
	asking := c.Overlays().Top() != nil
	if asking && !w.asking {
		w.letGo()
	}
	w.asking = asking
	if w.altDown && focused != fyne.Focusable(w.screen) {
		w.altDown = false
		if menu, ok := c.(interface{ DismissMenu() bool }); ok {
			menu.DismissMenu()
		}
		w.letGo()
		focused = c.Focused()
	}
	if focused == nil && c.Overlays().Top() == nil {
		w.focus()
	}
}

// focusLost lets go of what is held, unless it is for the click on a key of the
// keyboard that is drawn
func (w *lisaView) focusLost() {
	if w.keyboard != nil && !w.keyboard.touched {
		w.keyboard.letGoHeld()
		w.screen.button(false)
	}
}

func (w *lisaView) letGo() {
	if w.keyboard != nil {
		w.keyboard.letGo()
		w.screen.button(false)
	}
}

// Turning it off

/*
askToTurnOff is pressing the power switch, for the system to save its work, or
pulling the plug when there is no system to do it.
*/
func (w *lisaView) askToTurnOff() {
	if w.m == nil {
		return
	}
	about := "Turning it off presses its power switch: the Office System saves the work first. " +
		"Pulling the plug stops it at once, for when there is no system to do it."
	if w.setup.IsMac() {
		about = saveFirst
	}
	w.ask("Turn off "+short(w.setup.Name)+"?", about,
		"Turn off", w.shutDown, w.off)
}

const saveFirst = "Save the work and choose Shut Down in the Special menu first, as the Macintosh does not do it when it is turned off."

func (w *lisaView) ask(title, text, yes string, action func(), pull func()) {
	question := newBox(title, wrapped(text), w.window)
	question.answers(newButton("Cancel", question.Hide),
		danger("Pull the plug", func() { question.Hide(); pull() }),
		primary(yes, func() { question.Hide(); action() }))
	question.Show()
}

func (w *lisaView) shutDown() {
	w.resume()
	w.letGo()
	w.m.ShutDown()
	w.offering = true
}

/*
quit has the Lisa turned off for the application to end, and tells whether it
can end now. The first time it presses the power switch, as in the simple
frontend, and the second it pulls the plug. The Macintosh saves nothing when it
is turned off, so it is asked for.
*/
func (w *lisaView) quit() bool {
	switch {
	case w.stuck:
		return false
	case w.m == nil:
		// It is on its way, and has done nothing yet
		return true
	case w.quitting:
		w.off()
		return false
	}
	w.restarting = false
	closeBoxes(w.window)
	if w.setup.IsMac() && !w.m.IsShuttingDown() {
		w.ask("Turn off "+short(w.setup.Name)+" and quit?", saveFirst, "Turn off",
			func() { w.quitting = true; w.shutDown() }, func() { w.quitting = true; w.off() })
		return false
	}
	w.quitting = true
	w.shutDown()
	return false
}

func (w *lisaView) staysOn() {
	quitting := w.quitting
	w.restarting, w.quitting = false, false
	question := newBox("The Lisa has not switched off",
		wrapped("If it asks something, answer it and turn it off again. If not, pull the plug."), w.window)
	question.answers(
		danger("Pull the plug", func() { question.Hide(); w.quitting = quitting; w.off() }),
		primary("Close", question.Hide),
	)
	question.Show()
}

// off is for a Lisa that has switched off, or whose plug is pulled
func (w *lisaView) off() {
	if err := w.d.lib.Stop(); err != nil {
		w.couldNotStop(err)
		return
	}
	w.isOff()
}

// couldNotStop keeps a Lisa whose disks can not be written, for its user to make
// room for them
func (w *lisaView) couldNotStop(err error) {
	w.stuck = true
	question := newBox("The disks could not be written", wrapped(sentence(err)+
		".\n\nNothing is lost yet: make room for them, and try again."), w.window)
	question.answers(
		danger("Lose what it did", func() {
			question.Hide()
			w.d.lib.Discard()
			w.isOff()
		}),
		primary("Try again", func() {
			question.Hide()
			w.stuck = false
			w.off()
		}),
	)
	question.Resize(fyne.NewSize(460, 220))
	question.Show()
}

func (w *lisaView) isOff() {
	d := w.d
	w.forgetMachine()
	switch {
	case w.quitting:
		d.end()
	case w.restarting:
		// With the settings it has by now
		d.lisa = nil
		if setup, there := d.lib.Setup(w.setup.ID); there {
			w.setup = setup
		}
		if d.turnOn(w.setup); d.lisa == nil {
			// Something is asked first, or it can not be
			w.close()
		}
	default:
		w.close()
	}
}

func (w *lisaView) forgetMachine() {
	if w.m == nil {
		return
	}
	close(w.stop)
	w.letGo()
	closeBoxes(w.window)
	w.speaker.close()
	w.m, w.screen, w.keyboard, w.speaker, w.offering = nil, nil, nil, nil, false
}

// close goes back to the list
func (w *lisaView) close() {
	if w.window.FullScreen() {
		w.toggleFullScreen()
	}
	w.d.lisa = nil
	w.d.showList()
}

func (w *lisaView) askToRestart() {
	if w.m == nil {
		return
	}
	about := "It switches off, as with its power switch, which saves the work, and on again. "
	if w.setup.IsMac() {
		about = "It switches off and on again. Save the work first, as the Macintosh does not do it. "
	}
	w.ask("Restart "+short(w.setup.Name)+"?", about+"What was changed in its settings is used then.",
		"Restart", w.restart, func() {
			w.restarting = true
			w.off()
		})
}

func (w *lisaView) restart() {
	w.restarting = true
	w.shutDown()
}

// What the menu does

func (w *lisaView) toggleSpeed() {
	w.fullSpeed = !w.fullSpeed
	if w.m != nil {
		w.m.SetFullSpeed(w.fullSpeed)
	}
	w.check(w.speedItem, w.fullSpeed)
}

func (w *lisaView) resume() {
	if w.paused {
		w.togglePause()
	}
}

func (w *lisaView) togglePause() {
	if w.m == nil || w.m.IsShuttingDown() {
		return
	}
	w.paused = !w.paused
	if w.paused {
		w.letGo()
		if err := w.m.Suspend(); err != nil {
			w.d.report(err)
		}
	} else {
		w.m.Resume()
	}
	w.screen.paused, w.keyboard.paused = w.paused, w.paused
	w.speaker.pause(w.paused)
	w.check(w.pauseItem, w.paused)
}

// toggleFullScreen hides the menu too, as the Lisa has its own up there
func (w *lisaView) toggleFullScreen() {
	full := !w.window.FullScreen()
	// While it is full, Fyne does not fit the window to what is in it: done out of
	// that, it would give it another size in the middle of the change
	if full {
		w.d.sizeBefore = w.window.Canvas().Size()
		w.window.SetFullScreen(true)
		w.window.SetMainMenu(nil)
		w.arrange()
		w.bar.say("F11 leaves the full screen")
	} else {
		w.window.SetMainMenu(w.menu)
		w.arrangeAs(false)
		w.window.SetFullScreen(false)
		w.bar.say("")
		w.window.Resize(w.d.sizeBefore)
	}
}

func (w *lisaView) toggleKeyboard() {
	show := !w.d.showsKeyboard()
	w.d.app.Preferences().SetBool("keyboard", show)
	w.letGo()
	w.check(w.keyboardItem, show)
	w.arrange()
}

// sizeTo makes the window as big as its screen needs at some points to a pixel
func (w *lisaView) sizeTo(points float32) {
	if w.screen == nil || w.window.FullScreen() {
		return
	}
	shape := w.screen.shape()
	around := w.window.Canvas().Size().Subtract(w.screen.Size())
	// The most that fits in the monitor, if that does not
	most := w.d.fitting(fyne.NewSize(100000, 100000)).Subtract(around)
	points = max(min(points, most.Width/shape.Width, most.Height/shape.Height), 0.5)
	w.window.Resize(fyne.NewSize(shape.Width*points+around.Width, shape.Height*points+around.Height))
}

// takeSettings has the name and the speed as they are in the settings by now,
// which do not wait for it to restart
func (w *lisaView) takeSettings() {
	setup, there := w.d.lib.Setup(w.setup.ID)
	if !there {
		return
	}
	if setup.Name != w.setup.Name {
		w.setup.Name = setup.Name
		w.window.SetTitle(setup.Name)
	}
	if setup.FullSpeed != w.setup.FullSpeed {
		w.setup.FullSpeed = setup.FullSpeed
		if w.fullSpeed != setup.FullSpeed {
			w.toggleSpeed()
		}
	}
}

func (w *lisaView) paste() {
	if w.m == nil {
		return
	}
	if w.m.PasteLeft() > 0 {
		w.m.StopPaste()
		return
	}
	text := w.d.app.Clipboard().Content()
	if text == "" {
		w.bar.say("There is no text to paste")
		return
	}
	w.resume()
	w.letGo()
	missing := w.m.Paste(text)
	w.keyboard.forgetLock()
	if missing != "" {
		w.bar.sayFor(4*noteTime, "Left out, as no key types them: "+strings.Join(strings.Split(missing, ""), "  "))
	}
}

func (w *lisaView) copy() {
	if w.m == nil {
		return
	}
	if w.setup.IsMac() {
		w.bar.say("Only the Clipboard of the Office System can be copied, and this is a Macintosh")
		return
	}
	text, err := w.m.Copy()
	if err != nil {
		w.d.report(err)
		return
	}
	w.d.app.Clipboard().SetContent(text)
	w.bar.say(count(len([]rune(text)), "character", "characters") + " copied")
}

func (w *lisaView) saveScreenshot() {
	if w.screen == nil {
		return
	}
	base := filepath.Join(picturesFolder(), "izlisa "+time.Now().Format("2006-01-02 15.04.05"))
	name := base + ".png"
	create := func() (*os.File, error) { return os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644) }
	file, err := create()
	for i := 2; errors.Is(err, fs.ErrExist) && i < 100; i++ {
		name = fmt.Sprintf("%v %v.png", base, i)
		file, err = create()
	}
	if err == nil {
		err = png.Encode(file, w.screen.tall)
		if closed := file.Close(); err == nil {
			err = closed
		}
	}
	if err != nil {
		w.d.report(err)
		return
	}
	w.bar.say("Saved as " + name)
}

// withEmptyDrive does something that needs the drive empty, or tells how to have
// it
func (w *lisaView) withEmptyDrive(do func()) {
	if w.m == nil {
		return
	}
	file := w.m.Diskette()
	if file == "" {
		do()
		return
	}
	how := "The Lisa ejects its diskettes itself: on the desktop, select its icon and choose Eject in the Housekeeping menu, or press Apple-E."
	if w.setup.IsMac() {
		how = "The Macintosh XL ejects its diskettes itself: choose Eject in its File menu, or press Apple-E."
	}
	tell(short(library.NameOf(file))+" is in the drive", how, w.window)
}

func (w *lisaView) drive() place {
	return place{diskettes: true, setup: w.setup, chosen: w.insertDisk}
}

func (w *lisaView) insert()           { w.withEmptyDrive(func() { w.d.fromFile(w.drive()) }) }
func (w *lisaView) insertBlank()      { p := w.drive(); w.d.newDisk(&p.diskettes, p.chosen) }
func (w *lisaView) insertDownloaded() { w.d.fromSoftware(w.drive()) }

func (w *lisaView) insertDisk(disk library.Disk) {
	// It may have been turned off meanwhile
	if w.m != nil && w.d.report(w.d.lib.Insert(disk)) {
		w.bar.say(disk.Name() + " is in the drive")
	}
}

// dropped inserts the diskette left on the window
func (w *lisaView) dropped(file string) {
	w.withEmptyDrive(func() {
		w.d.useFile(file, func(disk library.Disk) { w.d.putIn(w.drive(), disk) })
	})
}

func (w *lisaView) showSettings() {
	if setup, there := w.d.lib.Setup(w.setup.ID); there {
		w.d.showSettings(setup, false)
	}
}

// The keyboard

func (w *lisaView) onKey(e *fyne.KeyEvent, down bool) {
	if w.m == nil {
		return
	}
	name := keyOf(e)
	w.altDown = down && (e.Name == desktop.KeyAltLeft || e.Name == desktop.KeyAltRight)
	if down && w.command(e, name) || name == "" || name == pauseKey.name {
		return
	}
	if !w.paused || !down {
		w.keyboard.hold(name, down)
	}
}

// command does what a key of the application does, if it is one
func (w *lisaView) command(e *fyne.KeyEvent, name string) bool {
	switch {
	case name == pauseKey.name:
		w.togglePause()
	case e.Name == fyne.KeyF1:
		w.askToTurnOff()
	case e.Name == fyne.KeyF2:
		w.insert()
	case e.Name == fyne.KeyF4:
		w.showSettings()
	case e.Name == fyne.KeyF5:
		w.toggleSpeed()
	case e.Name == fyne.KeyF8 && w.keyboard.held["Shift"] > 0:
		w.copy()
	case e.Name == fyne.KeyF8:
		w.paste()
	case e.Name == fyne.KeyF9:
		w.toggleKeyboard()
	case e.Name == fyne.KeyF11:
		w.toggleFullScreen()
	case e.Name == fyne.KeyF12:
		w.saveScreenshot()
	case e.Name == fyne.KeyEscape:
		w.m.StopPaste()
	default:
		return false
	}
	return true
}

// The bar at the bottom

type statusBar struct {
	object                   fyne.CanvasObject
	floppy, hardDisk         *canvas.Circle
	fullFloppy, fullHardDisk *canvas.Circle
	fullNote                 *canvas.Text
	fullBack                 *canvas.Rectangle
	diskette, state, note    *widget.Label
	hard                     *widget.Label
	noteUntil                time.Time
	overScreen               string
}

// The colours of the lights of the disks, that of the diskette and that of the
// hard disks
var (
	floppyLight   = color.NRGBA{0x30, 0xD0, 0x40, 0xFF}
	hardDiskLight = color.NRGBA{0xF0, 0x30, 0x30, 0xFF}
	noLight       = color.NRGBA{0x80, 0x80, 0x80, 0x60}
)

// fullSpeedState is told on the bar, and not over the screen all the time
const fullSpeedState = "Full speed"

// noteTime is how long something said in passing stays
const noteTime = 6 * time.Second

func newStatusBar() *statusBar {
	b := &statusBar{
		floppy: canvas.NewCircle(noLight), hardDisk: canvas.NewCircle(noLight),
		fullFloppy: canvas.NewCircle(color.Transparent), fullHardDisk: canvas.NewCircle(color.Transparent),
		fullNote: canvas.NewText("", color.White), fullBack: canvas.NewRectangle(color.Transparent),
		diskette: widget.NewLabel(""), state: widget.NewLabel(""), note: widget.NewLabel(""), hard: widget.NewLabel("Hard disk"),
	}
	b.note.Truncation = fyne.TextTruncateEllipsis
	b.note.Alignment = fyne.TextAlignTrailing
	b.object = container.NewStack(
		canvas.NewRectangle(theme.Color(theme.ColorNameBackground)),
		container.NewBorder(nil, nil,
			container.NewHBox(widget.NewLabel(""), light(b.floppy), b.diskette, light(b.hardDisk), b.hard, b.state), nil, b.note),
	)
	return b
}

func light(circle *canvas.Circle) fyne.CanvasObject {
	return container.NewCenter(container.NewGridWrap(fyne.NewSize(11, 11), circle))
}

// lights are the ones over the screen when it is all there is
func (b *statusBar) lights() fyne.CanvasObject {
	return container.NewPadded(container.NewHBox(light(b.fullFloppy), light(b.fullHardDisk),
		container.NewStack(b.fullBack, container.NewPadded(b.fullNote))))
}

func (b *statusBar) update(floppy, hardDisk bool, diskette, state string) {
	paint := func(circle *canvas.Circle, on bool, lit, unlit color.Color) {
		want := unlit
		if on {
			want = lit
		}
		if circle.FillColor != want {
			circle.FillColor = want
			circle.Refresh()
		}
	}
	paint(b.floppy, floppy, floppyLight, noLight)
	paint(b.hardDisk, hardDisk, hardDiskLight, noLight)
	paint(b.fullFloppy, floppy, floppyLight, color.Transparent)
	paint(b.fullHardDisk, hardDisk, hardDiskLight, color.Transparent)
	set := func(label *widget.Label, text string) {
		if label.Text != text {
			label.SetText(text)
		}
	}
	set(b.diskette, diskette)
	set(b.state, state)
	if b.note.Text != "" && time.Now().After(b.noteUntil) {
		b.say("")
	}
	over := b.note.Text
	if state != "" && state != fullSpeedState {
		over = strings.TrimSuffix(state+".  "+over, ".  ")
	}
	if over != b.overScreen {
		b.putOver(over)
	}
}

// putOver puts a text over the screen, which is all there is when it is full
func (b *statusBar) putOver(text string) {
	b.overScreen = text
	b.fullNote.Text = text
	b.fullBack.FillColor = color.Transparent
	if text != "" {
		b.fullBack.FillColor = color.NRGBA{A: 0xC0}
	}
	b.fullBack.Refresh()
	b.fullNote.Refresh()
}

// say tells something in passing
func (b *statusBar) say(text string) { b.sayFor(noteTime, text) }

func (b *statusBar) sayFor(long time.Duration, text string) {
	b.noteUntil = time.Now().Add(long)
	b.note.SetText(text)
}
