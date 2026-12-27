package main

import (
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/go-gl/glfw/v3.4/glfw"

	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

/*
lisaWindow is the window of a Lisa that is on. The keys and the mouse are the
Lisa's in it, so what is of the application goes on the function keys, the same
ones as in the simple frontend.
*/
type lisaWindow struct {
	d      *desk
	window fyne.Window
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
	// sizeBefore is that of the window before the full screen
	sizeBefore fyne.Size

	menu                                       *fyne.MainMenu
	pasteItem, fullItem, keyboardItem          *fyne.MenuItem
	speedItem, pauseItem, insertItem, turnItem *fyne.MenuItem

	// restarting is what to do once it is off, if it is to be on again
	restarting func()

	stop chan struct{}
	gone bool
}

func newLisaWindow(d *desk, setup library.Setup) *lisaWindow {
	w := &lisaWindow{d: d, setup: setup, window: d.app.NewWindow(setup.Name), stop: make(chan struct{})}
	w.fullSpeed = setup.FullSpeed
	w.bar = newStatusBar()
	w.notice = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{})
	w.notice.Wrapping = fyne.TextWrapWord
	w.makeMenu()
	w.window.SetPadded(false)
	w.window.SetCloseIntercept(w.leave)
	w.window.SetOnDropped(func(_ fyne.Position, files []fyne.URI) { w.dropped(files) })
	w.arrange()
	w.window.Resize(w.fitting(fyne.NewSize(1080, 860)))
	// A dialog has the keys, but these are of the window
	w.window.Canvas().(desktop.Canvas).SetOnKeyDown(func(e *fyne.KeyEvent) {
		if w.m != nil && (e.Name == fyne.KeyF9 || e.Name == fyne.KeyF11 || e.Name == fyne.KeyF12) {
			w.command(e, "")
		}
	})
	return w
}

// arrange puts in the window what there is to show
func (w *lisaWindow) arrange() { w.arrangeAs(w.window.FullScreen()) }

func (w *lisaWindow) arrangeAs(full bool) {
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

func (w *lisaWindow) focus() {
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

func (w *lisaWindow) makeMenu() {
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
		fyne.NewMenu("Lisa",
			w.insertItem,
			item("Settings…", key(fyne.KeyF4, 0), func() { w.d.showSettings(w.setup.ID) }),
			fyne.NewMenuItemSeparator(),
			w.speedItem, w.pauseItem,
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Restart…", unlessAsking(at, w.askToRestart)), w.turnItem,
			fyne.NewMenuItem("Leave it where it is", w.leave),
			fyne.NewMenuItemSeparator(),
			w.d.quitItem(),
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
			fyne.NewMenuItemSeparator(),
			item("All the Lisas and disks", key(fyne.KeyF3, 0), func() { w.d.showHome() }),
		),
		w.d.helpMenu(at),
	)
	w.window.SetMainMenu(w.menu)
}

func (w *lisaWindow) check(item *fyne.MenuItem, checked bool) {
	if item.Checked != checked {
		item.Checked = checked
		w.menu.Refresh()
	}
}

// Starting

func (w *lisaWindow) start() {
	run, err := w.d.lib.Start(w.setup)
	if err != nil {
		w.didNotStart(err)
		return
	}
	text := "Starting…"
	if !bridge.HasROM(w.setup.Model) {
		text += "\n\nThe first time, its boot ROM is downloaded from Bitsavers."
	}
	w.notice.SetText(text)
	w.d.changed()
	go func() {
		m, err := run()
		fyne.Do(w.d.unlessEnded(func() {
			w.d.lib.Started(w.setup, m)
			if w.gone {
				w.leftWhileStarting(m)
			} else if err != nil {
				w.didNotStart(err)
			} else {
				w.started(m)
			}
			w.d.changed()
		}))
	}()
}

// leftWhileStarting is for a Lisa whose window was closed before it was on: it
// has done nothing yet, and is left as it was
func (w *lisaWindow) leftWhileStarting(m *bridge.Machine) {
	if m == nil {
		return
	}
	leave := w.d.lib.Stop
	if m.WentOn() {
		leave = w.d.lib.PutAside
	}
	if err := leave(w.setup.ID); err != nil {
		w.d.showError(err, w.d.showHome())
	}
}

func (w *lisaWindow) didNotStart(err error) {
	w.notice.SetText("")
	question := newBox("The Lisa did not start", wrapped(sentence(err)), w.window)
	question.answers(
		newButton("Close", func() { question.Hide(); w.close() }),
		newButton("Settings…", func() { question.Hide(); w.close(); w.d.showSettings(w.setup.ID) }),
		primary("Try again", func() { question.Hide(); w.again() }),
	)
	question.Show()
}

// again starts it with the settings it has by now
func (w *lisaWindow) again() {
	if setup, there := w.d.lib.Setup(w.setup.ID); there {
		w.setup = setup
	}
	w.window.SetTitle(w.setup.Name)
	w.fullSpeed = w.setup.FullSpeed
	w.check(w.speedItem, w.fullSpeed)
	w.start()
}

func (w *lisaWindow) started(m *bridge.Machine) {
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

	if note := m.StartNote(); note != "" {
		tell("It has started afresh",
			"The Lisa could not go on from where you left it: "+note+".", w.window)
	} else if m.WentOn() {
		w.bar.say("It goes on from where you left it")
	}
}

// run draws the screen, 60 times a second
func (w *lisaWindow) run(stop chan struct{}) {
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

func (w *lisaWindow) frame() {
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
	case w.paused:
		state = "Paused"
	case left > 0:
		state = fmt.Sprintf("Typing, %v characters to go. Esc stops it", left)
	case w.fullSpeed:
		state = fullSpeedState
	}
	diskette := "No diskette"
	if file := w.m.Diskette(); file != "" {
		diskette = nameOf(file)
	}
	w.bar.update(w.m.FloppyLight(), w.m.HardDiskLight(), diskette, state)

	if w.offering && !shutting {
		// It was told to switch off, and has not in a while
		w.offering = false
		if !w.m.SwitchedOff() {
			w.staysOn()
		}
	}
	if w.m.SwitchedOff() && !w.stuck {
		w.off(true)
	} else if time.Now().After(w.saveAt) && !w.saving {
		w.save()
	}
}

// saveEvery is how often a Lisa is saved without stopping it, and saveRetry how
// long it waits when it is busy
const (
	saveEvery = time.Minute
	saveRetry = time.Second
)

// save has it saved where it is, in case izlisa does not get to end as it should
func (w *lisaWindow) save() {
	w.saveAt = time.Now().Add(saveEvery)
	save, err := w.d.lib.Checkpoint(w.setup.ID)
	if err != nil {
		w.bar.say("It could not be saved: " + err.Error())
		return
	}
	w.saving = true
	go func() {
		done, err := save()
		fyne.Do(w.d.unlessEnded(func() {
			w.saving = false
			if !done {
				w.saveAt = time.Now().Add(saveRetry)
			}
			if err != nil {
				w.bar.say("It could not be saved: " + err.Error())
			}
		}))
	}()
}

/*
watchFocus keeps the keyboard with the Lisa: nothing else in the window wants it
but the dialogs. Fyne opens the menu with Alt alone, which is the Apple key of
the Lisa and has to be its own.
*/
func (w *lisaWindow) watchFocus() {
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
func (w *lisaWindow) focusLost() {
	if w.keyboard != nil && !w.keyboard.touched {
		w.keyboard.letGoHeld()
		w.screen.button(false)
	}
}

func (w *lisaWindow) letGo() {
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
func (w *lisaWindow) askToTurnOff() {
	if w.m == nil {
		return
	}
	about := "Turning it off presses its power switch: the Office System saves the work first. " +
		"Pulling the plug stops it at once, for when there is no system to do it."
	if w.setup.IsMac() {
		about = "Save the work and choose Shut Down in the Special menu first, as the Macintosh does not do it when it is turned off."
	}
	w.ask("Turn off "+short(w.setup.Name)+"?", about,
		"Turn off", w.shutDown, func() { w.off(true) })
}

func (w *lisaWindow) ask(title, text, yes string, action func(), pull func()) {
	question := newBox(title, wrapped(text), w.window)
	question.answers(newButton("Cancel", question.Hide),
		danger("Pull the plug", func() { question.Hide(); pull() }),
		primary(yes, func() { question.Hide(); action() }))
	question.Show()
}

func (w *lisaWindow) shutDown() {
	w.resume()
	w.letGo()
	w.m.ShutDown()
	w.offering = true
	w.d.changed()
}

func (w *lisaWindow) staysOn() {
	question := newBox("The Lisa has not switched off",
		wrapped("If it asks something, answer it and turn it off again. If not, pull the plug."), w.window)
	question.answers(
		danger("Pull the plug", func() { question.Hide(); w.off(true) }),
		primary("Close", question.Hide),
	)
	question.Show()
	w.restarting = nil
	w.d.changed()
}

// off is for a Lisa that has switched off, or whose plug is pulled
func (w *lisaWindow) off(andClose bool) {
	if err := w.d.lib.Stop(w.setup.ID); err != nil {
		w.couldNotStop(err, andClose)
		return
	}
	w.isOff(andClose)
}

// couldNotStop keeps a Lisa whose disks can not be written, for its user to make
// room for them
func (w *lisaWindow) couldNotStop(err error, andClose bool) {
	w.stuck = true
	question := newBox("The disks could not be written", wrapped(sentence(err)+
		".\n\nNothing is lost yet: make room for them, and try again."), w.window)
	question.answers(
		danger("Lose what it did", func() {
			question.Hide()
			w.d.lib.Discard(w.setup.ID)
			w.isOff(andClose)
		}),
		primary("Try again", func() {
			question.Hide()
			w.stuck = false
			w.off(andClose)
		}),
	)
	question.Resize(fyne.NewSize(460, 220))
	question.Show()
}

func (w *lisaWindow) isOff(andClose bool) {
	restart := w.restarting
	w.restarting = nil
	w.forgetMachine()
	w.d.changed()
	if restart != nil {
		restart()
	} else if andClose {
		w.close()
	}
}

func (w *lisaWindow) forgetMachine() {
	if w.m == nil {
		return
	}
	close(w.stop)
	w.letGo()
	closeBoxes(w.window)
	w.speaker.close()
	w.m, w.screen, w.keyboard, w.speaker, w.offering = nil, nil, nil, nil, false
}

func (w *lisaWindow) close() {
	if !w.gone {
		w.gone = true
		w.d.lisaClosed(w)
		w.window.Close()
	}
}

func (w *lisaWindow) askToRestart() {
	if w.m == nil {
		return
	}
	about := "It switches off, as with its power switch, which saves the work, and on again. "
	if w.setup.IsMac() {
		about = "It switches off and on again. Save the work first, as the Macintosh does not do it. "
	}
	w.ask("Restart "+short(w.setup.Name)+"?", about+"What was changed in its settings is used then.",
		"Restart", w.restart, func() {
			w.restarting = w.restarted
			w.off(false)
		})
}

func (w *lisaWindow) restart() {
	w.restarting = w.restarted
	w.shutDown()
}

func (w *lisaWindow) restarted() {
	w.arrange()
	w.again()
}

// leave closes the window with the Lisa where it is, to go on another time. It
// tells whether it could.
func (w *lisaWindow) leave() {
	if w.stuck {
		return
	}
	if err := w.putAside(); err != nil {
		w.d.showError(err, w.window)
		return
	}
	w.close()
}

func (w *lisaWindow) putAside() error {
	if w.m == nil {
		// If it is on its way, leftWhileStarting sees to it
		return nil
	}
	w.letGo()
	if err := w.d.lib.PutAside(w.setup.ID); err != nil {
		return err
	}
	w.forgetMachine()
	w.d.changed()
	return nil
}

// What the menu does

func (w *lisaWindow) toggleSpeed() {
	w.fullSpeed = !w.fullSpeed
	if w.m != nil {
		w.m.SetFullSpeed(w.fullSpeed)
	}
	w.check(w.speedItem, w.fullSpeed)
}

func (w *lisaWindow) resume() {
	if w.paused {
		w.togglePause()
	}
}

func (w *lisaWindow) togglePause() {
	if w.m == nil || w.m.IsShuttingDown() {
		return
	}
	w.paused = !w.paused
	if w.paused {
		w.letGo()
		if err := w.m.Suspend(); err != nil {
			w.d.showError(err, w.window)
		}
	} else {
		w.m.Resume()
	}
	w.screen.paused, w.keyboard.paused = w.paused, w.paused
	w.speaker.pause(w.paused)
	w.check(w.pauseItem, w.paused)
}

// toggleFullScreen hides the menu too, as the Lisa has its own up there
func (w *lisaWindow) toggleFullScreen() {
	full := !w.window.FullScreen()
	// While it is full, Fyne does not fit the window to what is in it: done out of
	// that, it would give it another size in the middle of the change
	if full {
		w.sizeBefore = w.window.Canvas().Size()
		w.window.SetFullScreen(true)
		w.window.SetMainMenu(nil)
		w.arrange()
		w.bar.say("F11 leaves the full screen")
	} else {
		w.window.SetMainMenu(w.menu)
		w.arrangeAs(false)
		w.window.SetFullScreen(false)
		w.bar.say("")
		w.window.Resize(w.sizeBefore)
	}
}

func (w *lisaWindow) toggleKeyboard() {
	w.d.showKeyboard(!w.d.showsKeyboard())
}

// sizeTo makes the window as big as its screen needs at some points to a pixel
func (w *lisaWindow) sizeTo(points float32) {
	if w.screen == nil || w.window.FullScreen() {
		return
	}
	shape := w.screen.shape()
	around := w.window.Canvas().Size().Subtract(w.screen.Size())
	// The most that fits in the monitor, if that does not
	most := w.fitting(fyne.NewSize(100000, 100000)).Subtract(around)
	points = max(min(points, most.Width/shape.Width, most.Height/shape.Height), 0.5)
	w.window.Resize(fyne.NewSize(shape.Width*points+around.Width, shape.Height*points+around.Height))
}

// titleBar is about what the system puts around a window
const titleBar = 40

// fitting is a size, or less if the monitor has no room for it
func (w *lisaWindow) fitting(size fyne.Size) fyne.Size {
	monitor := glfw.GetPrimaryMonitor()
	if monitor == nil {
		return size
	}
	_, _, width, height := monitor.GetWorkarea()
	scale := w.window.Canvas().Scale()
	if runtime.GOOS == "darwin" || scale <= 0 {
		// It is measured in points there
		scale = 1
	}
	if width <= 0 || height <= 0 {
		return size
	}
	return size.Min(fyne.NewSize(float32(width)/scale, float32(height)/scale-titleBar))
}

// takeSettings has the name and the speed as they are in the settings by now,
// which do not wait for it to restart
func (w *lisaWindow) takeSettings() {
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

func (w *lisaWindow) paste() {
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

func (w *lisaWindow) copy() {
	if w.m == nil {
		return
	}
	if w.setup.IsMac() {
		w.bar.say("Only the Clipboard of the Office System can be copied, and this is a Macintosh")
		return
	}
	text, err := w.m.Copy()
	if err != nil {
		w.d.showError(err, w.window)
		return
	}
	w.d.app.Clipboard().SetContent(text)
	w.bar.say(count(len([]rune(text)), "character", "characters") + " copied")
}

func (w *lisaWindow) saveScreenshot() {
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
		w.d.showError(err, w.window)
		return
	}
	w.bar.say("Saved as " + name)
}

// insert chooses a diskette for the drive, which has to be empty
func (w *lisaWindow) insert() {
	if w.m == nil {
		return
	}
	if file := w.m.Diskette(); file != "" {
		how := "The Lisa ejects its diskettes itself: on the desktop, select its icon and choose Eject in the Housekeeping menu, or press Apple-E."
		if w.setup.IsMac() {
			how = "The Macintosh XL ejects its diskettes itself: choose Eject in its File menu, or press Apple-E."
		}
		tell(short(nameOf(file))+" is in the drive", how, w.window)
		return
	}
	w.d.chooseDisk(chooser{
		title: "Insert a diskette", diskettes: true, setup: w.setup, window: w.window,
		chosen: w.insertDisk,
	})
}

func (w *lisaWindow) insertDisk(disk library.Disk) {
	if w.m == nil {
		return
	}
	if holder, held := w.d.lib.Holder(disk); held {
		w.d.showError(fmt.Errorf("%v is in %v", disk.Name(), holder.Name), w.window)
		return
	}
	if err := w.m.Insert(disk.File); err != nil {
		w.d.showError(err, w.window)
		return
	}
	w.bar.say(disk.Name() + " is in the drive")
	w.d.changed()
}

// dropped adds the files left on the window, and inserts the diskette if it is
// only one
func (w *lisaWindow) dropped(files []fyne.URI) {
	w.d.importFiles(paths(files), w.window, func(disks []library.Disk) {
		if len(disks) == 1 && disks[0].IsDiskette {
			w.insertDisk(disks[0])
		} else {
			w.bar.say(count(len(disks), "disk", "disks") + " added to yours")
		}
	})
}

// The keyboard

func (w *lisaWindow) onKey(e *fyne.KeyEvent, down bool) {
	if w.m == nil {
		return
	}
	name := keyOf(e)
	w.altDown = down && (e.Name == desktop.KeyAltLeft || e.Name == desktop.KeyAltRight)
	if down {
		w.d.used = w.window
	}
	if down && w.command(e, name) || name == "" || name == pauseKey.name {
		return
	}
	if !w.paused || !down {
		w.keyboard.hold(name, down)
	}
}

// command does what a key of the application does, if it is one
func (w *lisaWindow) command(e *fyne.KeyEvent, name string) bool {
	switch {
	case name == pauseKey.name:
		w.togglePause()
	case e.Name == fyne.KeyF1:
		w.askToTurnOff()
	case e.Name == fyne.KeyF2:
		w.insert()
	case e.Name == fyne.KeyF3:
		w.d.showHome()
	case e.Name == fyne.KeyF4:
		w.d.showSettings(w.setup.ID)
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
