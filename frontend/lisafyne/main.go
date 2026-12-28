/*
Izlisa-desktop is izlisa as an application of the desktop: a window with the
Lisas of the user, and in its place the one that is on, with its menus. Their
disks are files of the user, used where they are. For two Lisas at once the
program is run twice.

The simple frontend, lisaebiten, does what it is told on the command line. This
one is told nothing, and shares with the application for Android what it does,
which is in the package bridge.
*/
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"github.com/go-gl/glfw/v3.4/glfw"

	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
	"github.com/ivanizag/izlisa/frontend/shared/version"
)

const (
	appID      = "org.izaguirre.izlisa.desktop"
	repository = "https://github.com/ivanizag/izlisa"
	manual     = repository + "/blob/main/frontend/lisafyne/README.md"
	activities = repository + "/blob/main/doc/activities/"
)

func main() {
	preferX11()
	folder := flag.String("folder", defaultFolder(), "the folder with the settings of the Lisas")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()
	if *showVersion {
		fmt.Println("izlisa-desktop", version.String())
		return
	}
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		fmt.Fprintln(os.Stderr, "Error: there is no display to open a window on. frontend/headless needs none.")
		os.Exit(1)
	}

	speakEnglish()
	nameApplication()
	a := app.NewWithID(appID)
	a.Lifecycle().SetOnStarted(placeAbout)
	a.SetIcon(appIcon)
	a.Settings().SetTheme(look{theme.DefaultTheme()})
	lib, err := library.Open(*folder)
	if err != nil {
		showFatal(a, *folder, err)
		os.Exit(1)
	}
	if err := openSound(); err != nil {
		fmt.Fprintln(os.Stderr, "There is no sound:", err)
	}
	running, end := context.WithCancel(context.Background())
	d := &desk{app: a, running: running, lib: lib}

	go d.watchSignals()
	go d.watchPages()
	// Another izlisa may have made a Lisa, or turned one off
	a.Lifecycle().SetOnEnteredForeground(func() { fyne.Do(d.unlessEnded(d.changed)) })

	d.openWindow()
	a.Run()

	d.ending.Lock()
	d.ended = true
	d.ending.Unlock()

	// The dialogs of the system go with it, which takes them a moment
	end()
	d.pickers.Wait()
	if d.temporary != "" {
		os.RemoveAll(d.temporary)
	}
	// However it ends, no disk is left half written
	bridge.CancelDownloads()
	if err := lib.Finish(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
	}
	d.downloads.Wait()
	lib.Close()
}

// unlessEnded is for what is given to fyne.Do from other goroutines and gets to
// the Lisas
func (d *desk) unlessEnded(do func()) func() {
	return func() {
		d.ending.Lock()
		defer d.ending.Unlock()
		if !d.ended {
			do()
		}
	}
}

/*
preferX11 has the windows go through XWayland on a Wayland desktop that has it.
Wayland lets no application bring its own window forward, and without libdecor
the change out of the full screen ends the connection.
*/
func preferX11() {
	if runtime.GOOS == "linux" && os.Getenv("DISPLAY") != "" {
		os.Unsetenv("WAYLAND_DISPLAY")
		os.Setenv("XDG_SESSION_TYPE", "x11")
	}
}

func showFatal(a fyne.App, folder string, err error) {
	fmt.Fprintln(os.Stderr, "Error:", err)
	w := a.NewWindow("izlisa")
	text := err.Error() + "\n\nIts folder is " + folder
	w.SetContent(container.NewBorder(nil, container.NewCenter(newButton("Close", w.Close)), nil, nil, wrapped(text)))
	w.Resize(fyne.NewSize(460, 180))
	w.CenterOnScreen()
	w.ShowAndRun()
}

// defaultFolder is where each system has applications keep what is theirs
func defaultFolder() string {
	if runtime.GOOS == "linux" {
		if data := os.Getenv("XDG_DATA_HOME"); filepath.IsAbs(data) {
			return filepath.Join(data, "izlisa")
		}
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, ".local", "share", "izlisa")
		}
	}
	if config, err := os.UserConfigDir(); err == nil {
		return filepath.Join(config, "izlisa")
	}
	return "izlisa"
}

// picturesFolder is where the screenshots go
func picturesFolder() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	if pictures := filepath.Join(home, "Pictures"); isFolder(pictures) {
		return pictures
	}
	return home
}

func isFolder(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.IsDir()
}

// desk is the application: a window with the Lisas, or with the one that is on
type desk struct {
	app    fyne.App
	lib    *library.Library
	window fyne.Window
	list   *lisaList
	// lisa is the one that is on, or nil
	lisa  *lisaView
	pages *pagesWindow

	// downloading is what is being downloaded, one at a time, or nothing
	downloading string
	downloads   sync.WaitGroup
	// giveUp asks whether to quit in the middle of it
	giveUp *box

	// running is over when the application ends, and picking is that a dialog of
	// the system is open
	running context.Context
	picking bool
	pickers sync.WaitGroup
	// temporary is the folder of what is made only to be seen
	temporary string
	// sizeBefore is that of the window before the full screen
	sizeBefore fyne.Size

	// ended is that there are no windows any more. Fyne calls then what it is
	// given on any goroutine, and ending is held while something is being done.
	ending sync.Mutex
	ended  bool
}

func (d *desk) openWindow() {
	d.window = d.app.NewWindow("izlisa")
	d.window.SetPadded(false)
	d.window.SetCloseIntercept(d.quit)
	d.window.SetOnDropped(func(_ fyne.Position, files []fyne.URI) {
		if dropped := paths(files); len(dropped) > 0 && boxOver(d.window.Canvas()) == nil {
			if d.lisa != nil {
				d.lisa.dropped(dropped[0])
			} else {
				d.useFile(dropped[0], d.newLisaWith)
			}
		}
	})
	// A dialog has the keys, but these are of the window
	d.window.Canvas().(desktop.Canvas).SetOnKeyDown(func(e *fyne.KeyEvent) {
		if w := d.lisa; w != nil && w.m != nil && (e.Name == fyne.KeyF9 || e.Name == fyne.KeyF11 || e.Name == fyne.KeyF12) {
			w.command(e, "")
		}
	})
	d.list = newLisaList(d)
	d.showList()
	d.window.Resize(d.fitting(fyne.NewSize(1080, 860)))
	d.window.CenterOnScreen()
	d.window.Show()
}

// showList has the window show the Lisas, with none on
func (d *desk) showList() {
	d.window.SetTitle("izlisa")
	d.window.SetMainMenu(d.list.menu)
	d.window.SetContent(d.list.content)
	d.changed()
}

// changed has the windows show what there is by now
func (d *desk) changed() {
	if d.lisa != nil {
		d.lisa.takeSettings()
	} else {
		d.list.refresh()
	}
	if d.pages != nil {
		d.pages.refresh()
	}
}

// titleBar is about what the system puts around a window
const titleBar = 40

// fitting is a size, or less if the monitor has no room for it
func (d *desk) fitting(size fyne.Size) fyne.Size {
	monitor := glfw.GetPrimaryMonitor()
	if monitor == nil {
		return size
	}
	_, _, width, height := monitor.GetWorkarea()
	scale := d.window.Canvas().Scale()
	if runtime.GOOS == "darwin" || scale <= 0 {
		// It is measured in points there
		scale = 1
	}
	if width <= 0 || height <= 0 {
		return size
	}
	return size.Min(fyne.NewSize(float32(width)/scale, float32(height)/scale-titleBar))
}

// fileMenu is the menu of what is not of the Lisa that is on. Its keys are only
// for the list: with a Lisa on, Control is a key of the Lisa.
func (d *desk) fileMenu(isList bool) *fyne.Menu {
	at := func() fyne.Window { return d.window }
	control := func(name fyne.KeyName, more fyne.KeyModifier) fyne.Shortcut {
		if !isList {
			return nil
		}
		return key(name, fyne.KeyModifierShortcutDefault|more)
	}
	create := item("New Lisa…", control(fyne.KeyN, 0), unlessAsking(at, d.newLisa))
	create.Disabled = !isList
	quit := item("Quit", control(fyne.KeyQ, 0), d.quit)
	quit.IsQuit = true
	return fyne.NewMenu("File",
		create,
		item("New window", control(fyne.KeyN, fyne.KeyModifierShift), d.newWindow),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("New blank disk…", unlessAsking(at, func() {
			d.newDisk(nil, func(disk library.Disk) { d.tellSaved(disk.Name()+" is ready", disk.File) })
		})),
		item("Download software…", control(fyne.KeyD, 0), unlessAsking(at, func() {
			d.chooseSoftware(nil, nil, func(disks []library.Disk) {
				d.tellSaved(count(len(disks), "disk", "disks")+" downloaded", filepath.Dir(disks[0].File))
			})
		})),
		item("Look inside a disk…", control(fyne.KeyO, 0), unlessAsking(at, d.lookInside)),
		fyne.NewMenuItemSeparator(),
		item("Printed pages…", control(fyne.KeyP, 0), d.showPages),
		fyne.NewMenuItemSeparator(),
		quit,
	)
}

// newWindow runs izlisa again, for another Lisa at the same time
func (d *desk) newWindow() {
	program, err := os.Executable()
	if err == nil {
		another := exec.Command(program, "-folder", d.lib.Folder())
		if err = another.Start(); err == nil {
			go another.Wait()
		}
	}
	d.report(err)
}

func (d *desk) tellSaved(title, file string) {
	folder := file
	if !isFolder(file) {
		folder = filepath.Dir(file)
	}
	box := newBox(title, wrapped("In "+file), d.window)
	box.answers(newButton("Open the folder", func() { box.Hide(); d.openFile(folder) }), primary("Close", func() { box.Hide() }))
	box.Resize(fyne.NewSize(480, 180))
	box.Show()
}

/*
turnOn turns on a Lisa. Its disks have to be where they were, and are asked for
if they are not.
*/
func (d *desk) turnOn(setup library.Setup) {
	if d.lisa != nil {
		return
	}
	if missing := d.lib.Missing(setup); len(missing) > 0 {
		d.askForMissing(setup, missing[0])
		return
	}
	if disk := d.unfit(setup); disk != "" {
		question := newBox("Turn on "+short(setup.Name)+"?", wrapped(disk+" is for the Macintosh XL, and this is a "+
			library.ModelName(setup.Model)+": it may not start, or not draw as it should."), d.window)
		question.answers(newButton("Cancel", question.Hide), newButton("Settings…", func() {
			question.Hide()
			d.showSettings(setup, false)
		}), primary("Turn it on", func() { question.Hide(); d.start(setup) }))
		question.Resize(fyne.NewSize(460, 180))
		question.Show()
		return
	}
	d.start(setup)
}

func (d *desk) start(setup library.Setup) {
	run, err := d.lib.Start(setup)
	if err != nil {
		d.changed()
		d.report(err)
		return
	}
	d.lisa = newLisaView(d, setup)
	d.lisa.start(run)
}

func (d *desk) askForMissing(setup library.Setup, missing string) {
	question := newBox("A disk of "+short(setup.Name)+" is missing", wrapped(
		library.NameOf(missing)+" is not where it was:\n\n"+missing), d.window)
	question.answers(
		newButton("Cancel", question.Hide),
		newButton("Settings…", func() { question.Hide(); d.showSettings(setup, false) }),
		primary("Find it…", func() {
			question.Hide()
			d.findDisk(missing, setup, func(found library.Disk) {
				setup = setup.Replaced(missing, found.File)
				if d.report(d.lib.Put(setup)) {
					d.changed()
					d.turnOn(setup)
				}
			})
		}),
	)
	question.Resize(fyne.NewSize(520, 220))
	question.Show()
}

// unfit is a disk of a Lisa that is for another model, or nothing
func (d *desk) unfit(setup library.Setup) string {
	for _, file := range append([]string{setup.Diskette, setup.NextDiskette}, setup.HardDisks...) {
		if disk, err := d.lib.Disk(file); err == nil && !disk.Fits(setup) {
			return disk.Name()
		}
	}
	return ""
}

func (d *desk) showsKeyboard() bool {
	return d.app.Preferences().Bool("keyboard")
}

// capturesMouse is whether the mouse is given to the Lisa with a click
func (d *desk) capturesMouse() bool {
	return d.app.Preferences().Bool("captureMouse")
}

/*
watchSignals has Control-C on the terminal as closing the window. The second one
does not wait for the Lisa, nor ask.

Fyne has it end the application at once, and starts to do it some time after the
windows are running: it is taken from it then.
*/
func (d *desk) watchSignals() {
	signals := make(chan os.Signal, 2)
	take := func() {
		signal.Reset(os.Interrupt, syscall.SIGTERM)
		signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	}
	take()
	d.app.Lifecycle().SetOnStarted(take)
	again := time.After(2 * time.Second)
	times := 0
	for {
		select {
		case <-again:
			take()
		case <-signals:
			times++
			if times > 1 {
				fyne.Do(d.unlessEnded(d.end))
				continue
			}
			fyne.Do(d.unlessEnded(func() {
				if d.lisa != nil {
					fmt.Fprintln(os.Stderr, "\nTurning the Lisa off. Control-C again stops it at once.")
				}
				d.quit()
			}))
		}
	}
}

/*
quit ends the application. A Lisa that is on is turned off first, for the system
to save its work: to be told again is not to wait for it.
*/
func (d *desk) quit() {
	if d.downloading != "" {
		if d.giveUp != nil && slices.Contains(boxes, d.giveUp) {
			return
		}
		d.giveUp = d.confirm("Quit izlisa?", d.downloading+" is being downloaded. It will have to be downloaded again from the beginning.", "Quit", func() {
			d.downloading = ""
			d.quit()
		})
		return
	}
	if d.lisa != nil && !d.lisa.quit() {
		return
	}
	d.end()
}

// end ends the loop of the windows. Fyne fails, once it has done it, if it could
// not watch its settings, as when the system has no more watches to give.
func (d *desk) end() {
	defer func() {
		if failed := recover(); failed != nil {
			fmt.Fprintln(os.Stderr, "Fyne:", failed)
		}
	}()
	d.app.Quit()
}

// watchPages puts away what is printed, and tells of it
func (d *desk) watchPages() {
	for range time.Tick(time.Second) {
		fyne.Do(d.unlessEnded(func() {
			pages, err := d.lib.TakePages()
			if err != nil {
				fmt.Fprintln(os.Stderr, "A printed page could not be kept:", err)
			}
			if pages == 0 {
				return
			}
			if d.lisa != nil {
				d.lisa.bar.say("The printer has finished " + count(pages, "page", "pages") + ": see File, Printed pages")
			}
			if d.pages != nil {
				d.pages.refresh()
			}
		}))
	}
}
