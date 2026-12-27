/*
Izlisa-desktop is izlisa as an application of the desktop: it keeps the Lisas of
the user and their disks, and each one that is on has a window with its menus.

The simple frontend, lisaebiten, does what it is told on the command line. This
one is told nothing, and shares with the application for Android what it does,
which is in the package bridge.
*/
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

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
	folder := flag.String("folder", defaultFolder(), "the folder with the Lisas and their disks")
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
	d := &desk{app: a, running: running, lib: lib, lisas: map[string]*lisaWindow{}, settings: map[string]*settingsWindow{}}

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-signals
		fyne.Do(d.quit)
	}()
	go d.watchPages()

	d.showHome()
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
	// However it ends, no Lisa is left half written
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
	text := err.Error()
	if errors.Is(err, library.ErrInUse) {
		text = "izlisa is open already."
	} else {
		text += "\n\nIts folder is " + folder
	}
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

// desk is the application: the window with everything, and one for each Lisa
type desk struct {
	app      fyne.App
	lib      *library.Library
	home     *homeWindow
	lisas    map[string]*lisaWindow
	settings map[string]*settingsWindow

	// downloading is what is being downloaded, one at a time, or nothing
	downloading string
	downloads   sync.WaitGroup

	// running is over when the application ends, and picking is that a dialog of
	// the system is open
	running context.Context
	picking bool
	pickers sync.WaitGroup
	// used is the last window that something was done on
	used fyne.Window
	// temporary is the folder of what is made only to be seen
	temporary string

	// ended is that there are no windows any more. Fyne calls then what it is
	// given on any goroutine, and ending is held while something is being done.
	ending sync.Mutex
	ended  bool
}

// changed has the windows show what there is by now
func (d *desk) changed() {
	if d.home != nil {
		d.home.refresh()
	}
	for _, s := range d.settings {
		s.refresh()
	}
	for _, w := range d.lisas {
		w.takeSettings()
	}
}

func (d *desk) showHome() fyne.Window {
	if d.home == nil {
		d.home = newHomeWindow(d)
		d.home.window.Show()
	} else {
		d.home.window.RequestFocus()
	}
	return d.home.window
}

func (d *desk) showSettings(id string) {
	if open := d.settings[id]; open != nil {
		open.window.RequestFocus()
		return
	}
	if setup, there := d.lib.Setup(id); there {
		d.settings[id] = newSettingsWindow(d, setup)
		d.settings[id].window.Show()
	}
}

/*
open goes to a Lisa, and turns it on if it is not. Of two that share a disk only
one can be on: the other has to be turned off first, or its plug pulled.
*/
func (d *desk) open(setup library.Setup, from fyne.Window) {
	d.used = from
	if open := d.lisas[setup.ID]; open != nil {
		open.window.RequestFocus()
		return
	}
	if other, shares := d.lib.SharesDisk(setup); shares {
		d.askAboutShared(setup, other, from)
		return
	}
	if d.lib.StartsAfresh(setup) {
		d.askAboutAfresh(setup, from)
		return
	}
	if disk := d.unfit(setup); disk != "" && !d.lib.IsAsleep(setup) {
		question := newBox("Turn on "+short(setup.Name)+"?", wrapped(disk+" is for the Macintosh XL, and this is a "+
			library.ModelName(setup.Model)+": it may not start, or not draw as it should."), from)
		question.answers(newButton("Cancel", question.Hide), newButton("Settings…", func() {
			question.Hide()
			d.showSettings(setup.ID)
		}), primary("Turn it on", func() { question.Hide(); d.turnOn(setup) }))
		question.Resize(fyne.NewSize(460, 180))
		question.Show()
		return
	}
	d.turnOn(setup)
}

// unfit is a disk of a Lisa that is for another model, or nothing
func (d *desk) unfit(setup library.Setup) string {
	for _, id := range append([]string{setup.Diskette, setup.NextDiskette}, setup.HardDisks...) {
		if disk, there := d.lib.Disk(id); there && !disk.Fits(setup) {
			return disk.Name()
		}
	}
	return ""
}

func (d *desk) turnOn(setup library.Setup) {
	w := newLisaWindow(d, setup)
	d.lisas[setup.ID] = w
	w.window.Show()
	w.start()
}

// askAboutAfresh is for a Lisa that was left where it was and has other settings
// now: it goes on only as the machine it was
func (d *desk) askAboutAfresh(setup library.Setup, from fyne.Window) {
	question := newBox("The settings have changed", wrapped(
		setup.Name+" was left where it was, and can go on only with the settings and the disks it had. "+
			"With the new ones it starts afresh, as after pulling the plug: what was not saved is lost."), from)
	question.answers(
		newButton("Cancel", question.Hide),
		danger("Start afresh", func() { question.Hide(); d.turnOn(setup) }),
		primary("Go on as it was", func() {
			question.Hide()
			if d.report(d.lib.Put(setup.AsLeft()), from) {
				d.changed()
				if setup, there := d.lib.Setup(setup.ID); there {
					d.open(setup, from)
				}
			}
		}),
	)
	question.Resize(fyne.NewSize(520, 220))
	question.Show()
}

func (d *desk) askAboutShared(setup, other library.Setup, from fyne.Window) {
	state := " is on"
	isOn := d.lib.On(other.ID) != nil
	if !isOn {
		state = " is where you left it"
	}
	question := newBox(short(setup.Name)+" shares a disk with "+short(other.Name),
		wrapped(other.Name+state+", and only one of them can have the disk. Go to it to turn it off as it should be. "+
			"If you pull its plug, what was not saved is lost."), from)
	buttons := []*button{newButton("Cancel", question.Hide)}
	if !isOn {
		buttons = append(buttons, danger("Pull its plug…", func() {
			question.Hide()
			d.askToPull(other, from, func() { d.open(setup, from) })
		}))
	}
	question.answers(append(buttons, primary("Go to "+short(other.Name), func() {
		question.Hide()
		d.open(other, from)
	}))...)
	question.Show()
}

// askToPull pulls the plug of a Lisa that was left where it was, if it is meant
func (d *desk) askToPull(setup library.Setup, window fyne.Window, done func()) {
	d.confirm("Pull the plug of "+short(setup.Name)+"?",
		"It starts afresh the next time, and what was not saved is lost. To turn it off as it should be, go on with it first.",
		"Pull the plug", window, func() {
			ok := d.report(d.lib.ForgetState(setup), window)
			d.changed()
			if ok {
				done()
			}
		})
}

func (d *desk) lisaClosed(w *lisaWindow) {
	delete(d.lisas, w.setup.ID)
	// There is always a window to go on from
	if len(d.lisas) == 0 {
		d.showHome()
	}
}

func (d *desk) showsKeyboard() bool {
	return d.app.Preferences().Bool("keyboard")
}

func (d *desk) showKeyboard(show bool) {
	d.app.Preferences().SetBool("keyboard", show)
	for _, w := range d.lisas {
		w.letGo()
		w.check(w.keyboardItem, show)
		w.arrange()
	}
}

func (d *desk) quitItem() *fyne.MenuItem {
	quit := fyne.NewMenuItem("Quit", d.quit)
	quit.IsQuit = true
	return quit
}

/*
quit leaves each Lisa where it is. One that can not be left keeps it open, and
the ones that are switching off or on their way are left to Finish.
*/
func (d *desk) quit() {
	if d.downloading != "" {
		at := d.showHome()
		d.confirm("Quit izlisa?", d.downloading+" is being downloaded. It will have to be downloaded again from the beginning.", "Quit", at, func() {
			d.downloading = ""
			d.quit()
		})
		return
	}
	var left []*lisaWindow
	for _, w := range d.lisas {
		var err error
		if w.stuck {
			err = fmt.Errorf("the disks of %v could not be written", w.setup.Name)
		} else if w.m == nil || w.m.IsShuttingDown() {
			continue
		} else {
			err = w.putAside()
		}
		if err != nil {
			// There is nothing in the windows of the others any more
			for _, w := range left {
				w.close()
			}
			w.window.RequestFocus()
			d.showError(err, w.window)
			return
		}
		left = append(left, w)
	}
	for _, w := range left {
		w.gone = true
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
			for _, w := range d.lisas {
				w.bar.say("The printer has finished " + count(pages, "page", "pages") + ": F3 and Printed pages")
			}
			d.changed()
		}))
	}
}
