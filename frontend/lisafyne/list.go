package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// lisaList is what the window has with no Lisa on: all of them
type lisaList struct {
	d       *desk
	content fyne.CanvasObject
	rows    *fyne.Container
	menu    *fyne.MainMenu
}

func newLisaList(d *desk) *lisaList {
	h := &lisaList{d: d, rows: container.NewVBox()}
	h.content = container.NewPadded(container.NewVScroll(container.NewPadded(h.rows)))
	h.menu = fyne.NewMainMenu(d.fileMenu(true), d.helpMenu(func() fyne.Window { return d.window }))
	return h
}

func (h *lisaList) refresh() {
	d := h.d
	setups := d.lib.Setups()
	create := newIconButton("New Lisa…", theme.ContentAddIcon(), d.newLisa)
	if len(setups) == 0 {
		create.Importance = widget.HighImportance
		h.rows.Objects = []fyne.CanvasObject{spacer(),
			container.NewCenter(widget.NewLabel("There are no Lisas yet.")), container.NewCenter(create), spacer()}
		h.rows.Refresh()
		return
	}
	var rows []fyne.CanvasObject
	for _, setup := range setups {
		rows = append(rows, h.row(setup))
	}
	rows = append(rows, container.NewHBox(create))
	if slices.ContainsFunc(setups, func(s library.Setup) bool { return !bridge.HasROM(s.Model) }) {
		rows = append(rows, small("The first time a Lisa is turned on, its boot ROM is downloaded from Bitsavers."))
	}
	h.rows.Objects = rows
	h.rows.Refresh()
}

func memoryOf(ramKb int) string {
	if ramKb%1024 == 0 {
		return fmt.Sprintf("%v MB", ramKb/1024)
	}
	return fmt.Sprintf("%vK", ramKb)
}

func (h *lisaList) row(setup library.Setup) fyne.CanvasObject {
	d := h.d
	var about []string
	if name := library.ModelName(setup.Model); name != setup.Name {
		about = append(about, name)
	}
	about = append(about, memoryOf(setup.RamKb))
	var names []string
	missing := d.lib.Missing(setup)
	for _, file := range append([]string{setup.Diskette, setup.NextDiskette}, setup.HardDisks...) {
		if slices.Contains(missing, file) {
			names = append(names, library.NameOf(file)+" (missing)")
		} else if file != "" {
			names = append(names, library.NameOf(file))
		}
	}
	if len(names) == 0 {
		names = []string{"No disks"}
	}
	about = append(about, strings.Join(names, ", "))

	title := setup.Name
	on := primary("Turn on", func() { d.turnOn(setup) })
	elsewhere := d.lib.IsElsewhere(setup)
	if elsewhere {
		title += "  ·  On in another window"
		on.Disable()
	}
	var more *button
	more = newIconButton("", theme.MoreVerticalIcon(), func() {
		remove := fyne.NewMenuItem("Delete…", func() { d.askToDelete(setup) })
		remove.Disabled = elsewhere
		showMenu(more,
			fyne.NewMenuItem("Settings…", func() { d.showSettings(setup, false) }),
			fyne.NewMenuItem("Duplicate", func() {
				_, err := d.lib.Duplicate(setup)
				d.report(err)
				d.changed()
			}),
			fyne.NewMenuItem("Parameter memory…", func() { d.showParameterMemory(setup) }),
			fyne.NewMenuItemSeparator(), remove)
	})
	buttons := container.NewHBox(on, newIconButton("", theme.SettingsIcon(), func() { d.showSettings(setup, false) }), more)
	return widget.NewCard("", "", container.NewBorder(nil, nil, widget.NewIcon(theme.ComputerIcon()),
		container.NewCenter(buttons), container.NewVBox(heading(title), small(strings.Join(about, "  ·  ")))))
}

// showMenu shows a menu under a button
func showMenu(under *button, items ...*fyne.MenuItem) {
	c := fyne.CurrentApp().Driver().CanvasForObject(under)
	widget.NewPopUpMenu(fyne.NewMenu("", items...), c).ShowAtRelativePosition(fyne.NewPos(0, under.Size().Height), under)
}

func (d *desk) askToDelete(setup library.Setup) {
	d.confirm("Delete "+short(setup.Name)+"?", "Its settings and its parameter memory are lost. The files of its disks stay where they are.", "Delete", func() {
		d.report(d.lib.Remove(setup))
		d.changed()
	})
}

// newLisa offers a blank Lisa, and some that are ready to turn on
func (d *desk) newLisa() {
	var box *box
	offer := func(icon fyne.Resource, title, about string, action func()) fyne.CanvasObject {
		choose := newButton("Create", func() { box.Hide(); action() })
		return container.NewBorder(nil, nil, widget.NewIcon(icon), container.NewCenter(choose),
			container.NewVBox(heading(title), small(about)))
	}
	list := container.NewVBox(
		offer(theme.ComputerIcon(), "Blank Lisa",
			"With no disks. Its settings open, to choose everything.", func() { d.showSettings(d.lib.NewSetup(izlisa.Model25), true) }),
		widget.NewSeparator(),
		heading("Proposed configurations"),
		offer(theme.DownloadIcon(), "The Office System, ready to use",
			"A Lisa 2/5 with the system on its hard disk. Downloads "+downloadOf(bridge.ReadyOffice)+".", d.beginReady),
		offer(theme.DownloadIcon(), "Install the Office System",
			"A Lisa 2/5 with a blank hard disk and the diskettes, as in 1984. Downloads "+
				downloadOf(bridge.OfficeDiskettes)+".", d.beginInstalling),
		offer(theme.DownloadIcon(), "A Macintosh XL with MacWorks",
			"A Lisa made into a Macintosh, up to the Finder. Downloads "+
				downloadOf(bridge.MacWorks)+".", d.beginMac),
	)
	box = newNote("New Lisa", "Cancel", container.NewVScroll(container.NewPadded(list)), d.window)
	box.Resize(fyne.NewSize(740, 520))
	box.Show()
}

func downloadOf(name string) string { return library.SizeOf(softwareNamed(name).DownloadKb) }

// newLisaWith is a new one with a disk in it, which may be only for the Macintosh
// XL
func (d *desk) newLisaWith(disk library.Disk) {
	setup := d.lib.NewSetup(izlisa.Model25)
	if !disk.Fits(setup) {
		setup = d.lib.NewSetup(izlisa.ModelXL)
	}
	if disk.IsDiskette {
		setup.Diskette = disk.File
	} else {
		setup.HardDisks = []string{disk.File}
	}
	d.showSettings(setup, true)
}

var models = []struct{ model, about string }{
	{izlisa.Model25, "1984. The one to choose, with a ProFile, the external hard disk."},
	{izlisa.Model210, "1984. The hard disk, the Widget, is inside."},
	{izlisa.ModelXL, "1985. A Lisa 2/10 made into a Macintosh, with square pixels. It runs MacWorks, and nothing of the Lisa."},
}

func (d *desk) chooseModel(current string, chosen func(string)) {
	var box *box
	list := container.NewVBox()
	for _, m := range models {
		name := library.ModelName(m.model)
		if m.model == current {
			name += "  ·  the one it is"
		}
		choose := newButton("Choose", func() { box.Hide(); chosen(m.model) })
		list.Add(container.NewBorder(nil, nil, nil, container.NewCenter(choose), container.NewVBox(heading(name), small(m.about))))
	}
	box = newNote("Model", "Cancel", list, d.window)
	box.Resize(fyne.NewSize(560, 340))
	box.Show()
}

// The proposed configurations: a Lisa does little without a system

func (d *desk) begin(setup library.Setup) {
	if d.report(d.lib.Put(setup)) {
		d.changed()
		d.turnOn(setup)
	}
}

func (d *desk) beginReady() {
	d.download(softwareNamed(bridge.ReadyOffice), func(disks []library.Disk) {
		setup := d.lib.NewSetup(izlisa.Model25)
		setup.HardDisks = []string{disks[0].File}
		d.begin(setup)
	})
}

// beginInstalling tells first what to do: the boot ROM looks at the hard disk
// first, and has to be told
func (d *desk) beginInstalling() {
	s := softwareNamed(bridge.OfficeDiskettes)
	question := newBox("Install the Office System", wrapped(
		"First choose a folder for the diskettes and the new hard disk.\n\n"+
			"The hard disk is blank, so the Lisa stops with error 84. Press Alt-3, which is Apple-3, Startup From, and then Alt-2, the diskette.\n\n"+
			"The installer asks for the other diskettes as it ejects each one: put them in with F2. It asks for the first one again at the end."), d.window)
	question.answers(
		newButton("Cancel", question.Hide),
		newButton("Step by step", func() { d.browse(activities + "installing.md") }),
		primary("Choose the folder…", func() {
			question.Hide()
			d.download(s, func(disks []library.Disk) {
				// They are in the order of the catalogue, and may have other names
				first := disks[slices.Index(s.Disks, bridge.OfficeInstaller)]
				hard, err := d.lib.Create(library.FreeFile(filepath.Dir(first.File), "ProFile", ".dc42"), 10*1024)
				if d.report(err) {
					setup := d.lib.NewSetup(izlisa.Model25)
					setup.Diskette, setup.HardDisks = first.File, []string{hard.File}
					d.begin(setup)
				}
			})
		}),
	)
	question.Resize(fyne.NewSize(540, 340))
	question.Show()
}

// beginMac gets to the Finder by itself: with no hard disk its ROM has nothing
// to ask, and the System goes in after MacWorks
func (d *desk) beginMac() {
	d.download(softwareNamed(bridge.MacWorks), func(disks []library.Disk) {
		setup := d.lib.NewSetup(izlisa.ModelXL)
		setup.Diskette, setup.NextDiskette = disks[0].File, disks[1].File
		d.begin(setup)
	})
}
