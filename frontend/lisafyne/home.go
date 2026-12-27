package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/image/draw"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// homeWindow has the Lisas, the disks and what was printed
type homeWindow struct {
	d      *desk
	window fyne.Window
	tabs   *container.AppTabs

	lisas, pages *fyne.Container

	disks    []library.Disk
	list     *widget.List
	detail   *fyne.Container
	selected string
	// contents are what was read of the disk selected, by its file and time
	contentsOf string
	contents   *diskContents

	// ticked are all the pages, with the ones to do something with
	ticked       map[string]bool
	tickedByHand bool
	shown        string
}

func newHomeWindow(d *desk) *homeWindow {
	h := &homeWindow{d: d, window: d.app.NewWindow("izlisa"), ticked: map[string]bool{}}
	h.lisas = container.NewVBox()
	h.pages = container.NewStack()
	h.tabs = container.NewAppTabs(
		container.NewTabItemWithIcon("Lisas", theme.ComputerIcon(), container.NewVScroll(container.NewPadded(h.lisas))),
		container.NewTabItemWithIcon("Disks", theme.StorageIcon(), h.makeDisks()),
		container.NewTabItemWithIcon("Printed pages", theme.DocumentPrintIcon(), h.pages),
	)
	h.makeMenu()
	h.window.SetContent(h.tabs)
	h.window.SetOnClosed(func() { d.home = nil })
	h.window.SetCloseIntercept(h.close)
	h.window.SetOnDropped(func(_ fyne.Position, files []fyne.URI) {
		h.tabs.SelectIndex(1)
		d.importFiles(paths(files), h.window, h.showAdded)
	})
	h.window.Resize(fyne.NewSize(900, 640))
	h.window.CenterOnScreen()
	h.refresh()
	return h
}

func (h *homeWindow) makeMenu() {
	control := func(name fyne.KeyName) fyne.Shortcut { return key(name, fyne.KeyModifierShortcutDefault) }
	d := h.d
	at := func() fyne.Window { return h.window }
	quit := d.quitItem()
	quit.Shortcut = control(fyne.KeyQ)
	tab := func(label string, index int, name fyne.KeyName) *fyne.MenuItem {
		return item(label, control(name), func() { h.tabs.SelectIndex(index) })
	}
	h.window.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu("File",
			item("New Lisa…", control(fyne.KeyN), unlessAsking(at, func() { h.newLisa(nil) })),
			fyne.NewMenuItemSeparator(),
			item("Add disk images…", control(fyne.KeyO), unlessAsking(at, func() { d.addDisks(h.window, h.showAdded) })),
			item("New empty disk…", key(fyne.KeyN, fyne.KeyModifierShortcutDefault|fyne.KeyModifierShift), unlessAsking(at, func() { d.newDisk(nil, h.window, h.showAdded) })),
			item("Download software…", control(fyne.KeyD), unlessAsking(at, func() { d.chooseSoftware(nil, nil, h.window, h.showAdded) })),
			fyne.NewMenuItemSeparator(),
			fyne.NewMenuItem("Open the folder of the disks", func() { d.openFile(d.lib.DisksFolder()) }),
			item("Close the window", control(fyne.KeyW), h.close),
			quit,
		),
		fyne.NewMenu("View",
			tab("Lisas", 0, fyne.Key1), tab("Disks", 1, fyne.Key2), tab("Printed pages", 2, fyne.Key3),
		),
		d.helpMenu(at),
	))
}

// close is also the end if there is no other window, and a download would go with
// it
func (h *homeWindow) close() {
	if h.d.downloading != "" && len(h.d.lisas)+len(h.d.settings) == 0 {
		h.d.quit()
		return
	}
	h.window.Close()
}

func (h *homeWindow) refresh() {
	h.refreshLisas()
	h.refreshDisks()
	h.refreshPages()
}

// The Lisas

func (h *homeWindow) refreshLisas() {
	setups := h.d.lib.Setups()
	if len(setups) == 0 {
		create := newIconButton("New Lisa…", theme.ContentAddIcon(), func() { h.newLisa(nil) })
		create.Importance = widget.HighImportance
		h.lisas.Objects = []fyne.CanvasObject{spacer(),
			container.NewCenter(widget.NewLabel("There are no Lisas yet.")), container.NewCenter(create), spacer()}
		h.lisas.Refresh()
		return
	}
	rows := []fyne.CanvasObject{}
	for _, setup := range setups {
		rows = append(rows, h.lisaRow(setup))
	}
	rows = append(rows, container.NewHBox(newIconButton("New Lisa…", theme.ContentAddIcon(), func() { h.newLisa(nil) })))
	if slices.ContainsFunc(setups, func(s library.Setup) bool { return !bridge.HasROM(s.Model) }) {
		rows = append(rows, small("The first time a Lisa is turned on, its boot ROM is downloaded from Bitsavers."))
	}
	h.lisas.Objects = rows
	h.lisas.Refresh()
}

func memoryOf(ramKb int) string {
	if ramKb%1024 == 0 {
		return fmt.Sprintf("%v MB", ramKb/1024)
	}
	return fmt.Sprintf("%vK", ramKb)
}

func (h *homeWindow) lisaRow(setup library.Setup) fyne.CanvasObject {
	d := h.d
	var about []string
	if name := library.ModelName(setup.Model); name != setup.Name {
		about = append(about, name)
	}
	about = append(about, memoryOf(setup.RamKb))
	var names []string
	for _, id := range append([]string{setup.Diskette, setup.NextDiskette}, setup.HardDisks...) {
		if disk, there := d.lib.Disk(id); there {
			names = append(names, disk.Name())
		} else if id != "" {
			names = append(names, nameOf(id)+" (missing or damaged)")
		}
	}
	if len(names) == 0 {
		names = []string{"No disks"}
	}
	about = append(about, strings.Join(names, ", "))

	open := func() { d.open(setup, h.window) }
	label, state := "Turn on", "Off"
	switch on := d.lib.On(setup.ID); {
	case on != nil && on.Machine == nil:
		label, state = "Go to it", "Starting…"
	case on != nil && on.IsShuttingDown():
		label, state = "Go to it", "Switching off…"
	case on != nil:
		label, state = "Go to it", "On"
	case d.lib.IsAsleep(setup):
		label, state = "Go on", "Where you left it"
	}
	var more *button
	more = newIconButton("", theme.MoreVerticalIcon(), func() {
		pop := widget.NewPopUpMenu(h.lisaMenu(setup), h.window.Canvas())
		pop.ShowAtRelativePosition(fyne.NewPos(0, more.Size().Height), more)
	})
	buttons := container.NewHBox(
		primary(label, open),
		newIconButton("", theme.SettingsIcon(), func() { d.showSettings(setup.ID) }), more)
	return widget.NewCard("", "", container.NewBorder(nil, nil, widget.NewIcon(theme.ComputerIcon()),
		container.NewCenter(buttons),
		container.NewVBox(heading(setup.Name+"  ·  "+state), small(strings.Join(about, "  ·  ")))))
}

func (h *homeWindow) lisaMenu(setup library.Setup) *fyne.Menu {
	d := h.d
	isOn := d.lib.On(setup.ID) != nil
	pull := fyne.NewMenuItem("Pull its plug…", func() {
		d.askToPull(setup, h.window, func() {})
	})
	pull.Disabled = !d.lib.IsAsleep(setup)
	remove := fyne.NewMenuItem("Delete…", func() { d.askToDeleteLisa(setup, h.window) })
	remove.Disabled = isOn
	return fyne.NewMenu("",
		fyne.NewMenuItem("Settings…", func() { d.showSettings(setup.ID) }),
		fyne.NewMenuItem("Duplicate", func() {
			_, err := d.lib.Duplicate(setup)
			d.report(err, h.window)
			d.changed()
		}),
		fyne.NewMenuItem("Parameter memory…", func() { d.showParameterMemory(setup, h.window) }),
		fyne.NewMenuItemSeparator(), pull, remove)
}

func (d *desk) askToDeleteLisa(setup library.Setup, window fyne.Window) {
	about := "Its settings and its parameter memory are lost. Its disks stay among yours."
	if d.lib.IsAsleep(setup) {
		about += "\n\nIt was left where it was: what was not saved then is lost too. To save it, go on with it and turn it off first."
	}
	d.confirm("Delete "+short(setup.Name)+"?", about, "Delete", window, func() {
		if open := d.settings[setup.ID]; open != nil {
			open.window.Close()
		}
		// Its window may be the one that is closed by now
		at := d.showHome()
		d.report(d.lib.Remove(setup), at)
		d.changed()
	})
}

// newLisa offers a blank Lisa, and some that are ready to turn on. With a disk to
// put in it there is only the blank one.
func (h *homeWindow) newLisa(disk *library.Disk) {
	if disk != nil {
		h.blankLisa(disk)
		return
	}
	var box *box
	offer := func(icon fyne.Resource, title, about string, action func()) fyne.CanvasObject {
		choose := newButton("Create", func() { box.Hide(); action() })
		return container.NewBorder(nil, nil, widget.NewIcon(icon), container.NewCenter(choose),
			container.NewVBox(heading(title), small(about)))
	}
	list := container.NewVBox(
		offer(theme.ComputerIcon(), "Blank Lisa",
			"With no disks. Its settings open, to choose everything.", func() { h.blankLisa(nil) }),
		widget.NewSeparator(),
		heading("Proposed configurations"),
		offer(theme.DownloadIcon(), "The Office System, ready to use",
			"A Lisa 2/5 with the system on its hard disk. Downloads "+downloadOf(bridge.ReadyOffice)+".", h.beginReady),
		offer(theme.DownloadIcon(), "Install the Office System",
			"A Lisa 2/5 with a blank hard disk and the diskettes, as in 1984. Downloads "+
				downloadOf(bridge.OfficeDiskettes)+", unless you have them.", h.beginInstalling),
		offer(theme.DownloadIcon(), "A Macintosh XL with MacWorks",
			"A Lisa made into a Macintosh, up to the Finder. Downloads "+
				downloadOf(bridge.MacWorks)+", unless you have its diskettes.", h.beginMac),
	)
	box = newNote("New Lisa", "Cancel", container.NewVScroll(container.NewPadded(list)), h.window)
	box.Resize(fyne.NewSize(740, 520))
	box.Show()
}

func downloadOf(name string) string { return library.SizeOf(softwareNamed(name).DownloadKb) }

// blankLisa makes a Lisa and shows its settings, with a disk in it if there is
// one, which may be only for the Macintosh XL
func (h *homeWindow) blankLisa(disk *library.Disk) {
	d := h.d
	model := izlisa.Model25
	if disk != nil && !disk.Fits(library.Setup{Model: model}) {
		model = izlisa.ModelXL
	}
	setup := d.lib.NewSetup(model)
	if disk != nil && disk.IsDiskette {
		setup.Diskette = disk.ID()
	} else if disk != nil {
		setup.HardDisks = []string{disk.ID()}
	}
	if d.report(d.lib.Put(setup), h.window) {
		h.tabs.SelectIndex(0)
		d.changed()
		d.showSettings(setup.ID)
	}
}

var models = []struct{ model, about string }{
	{izlisa.Model25, "1984. The one to choose, with a ProFile, the external hard disk."},
	{izlisa.Model210, "1984. The hard disk, the Widget, is inside."},
	{izlisa.ModelXL, "1985. A Lisa 2/10 made into a Macintosh, with square pixels. It runs MacWorks, and nothing of the Lisa."},
}

func (d *desk) chooseModel(current string, window fyne.Window, chosen func(string)) {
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
	box = newNote("Model", "Cancel", list, window)
	box.Resize(fyne.NewSize(560, 340))
	box.Show()
}

// The proposed configurations: a Lisa does little without a system

func (h *homeWindow) begin(setup library.Setup) {
	if h.d.report(h.d.lib.Put(setup), h.window) {
		h.tabs.SelectIndex(0)
		h.d.changed()
		h.d.open(setup, h.window)
	}
}

func (h *homeWindow) beginReady() {
	h.d.download(softwareNamed(bridge.ReadyOffice), h.window, func(disks []library.Disk) {
		setup := h.d.lib.NewSetup(izlisa.Model25)
		setup.HardDisks = []string{disks[0].ID()}
		h.begin(setup)
	})
}

// beginInstalling tells first what to do: the boot ROM looks at the hard disk
// first, and has to be told
func (h *homeWindow) beginInstalling() {
	d := h.d
	s := softwareNamed(bridge.OfficeDiskettes)
	begin := func(disks []library.Disk) {
		hard, err := d.lib.Create("ProFile", 10*1024)
		if !d.report(err, h.window) {
			return
		}
		setup := d.lib.NewSetup(izlisa.Model25)
		setup.HardDisks = []string{hard.ID()}
		// They are in the order of the catalogue, and may have other names
		if at := slices.Index(s.Disks, bridge.OfficeInstaller); at >= 0 && at < len(disks) {
			setup.Diskette = disks[at].ID()
		}
		h.begin(setup)
	}
	here := h.disksOf(s)
	label := "Download"
	if here != nil {
		label = "Begin"
	}
	question := newBox("Install the Office System", wrapped(
		"The hard disk is blank, so the Lisa stops with error 84. Press Alt-3, which is Apple-3, Startup From, and then Alt-2, the diskette.\n\n"+
			"The installer asks for the other diskettes as it ejects each one: put them in with F2. It asks for the first one again at the end."), h.window)
	question.answers(
		newButton("Cancel", question.Hide),
		newButton("Step by step", func() { d.browse(activities + "installing.md") }),
		primary(label, func() {
			question.Hide()
			if here != nil {
				begin(here)
			} else {
				d.download(s, h.window, begin)
			}
		}),
	)
	question.Resize(fyne.NewSize(520, 300))
	question.Show()
}

// beginMac gets to the Finder by itself: with no hard disk its ROM has nothing
// to ask, and the System goes in after MacWorks
func (h *homeWindow) beginMac() {
	d := h.d
	s := softwareNamed(bridge.MacWorks)
	begin := func(disks []library.Disk) {
		setup := d.lib.NewSetup(izlisa.ModelXL)
		setup.Diskette, setup.NextDiskette = disks[0].ID(), disks[1].ID()
		h.begin(setup)
	}
	if here := h.disksOf(s); here != nil {
		begin(here)
	} else {
		d.download(s, h.window, begin)
	}
}

// disksOf are the disks of some software, in its order, if all are here already
func (h *homeWindow) disksOf(s software) []library.Disk {
	var here []library.Disk
	disks := h.d.lib.Disks()
	for _, name := range s.Disks {
		at := slices.IndexFunc(disks, func(disk library.Disk) bool { return disk.Name() == name })
		if at < 0 {
			return nil
		}
		here = append(here, disks[at])
	}
	return here
}

// The disks

func (h *homeWindow) makeDisks() fyne.CanvasObject {
	d := h.d
	h.list = widget.NewList(
		func() int { return len(h.disks) },
		func() fyne.CanvasObject {
			name := widget.NewLabel("")
			name.Truncation = fyne.TextTruncateEllipsis
			return container.NewBorder(nil, nil, widget.NewIcon(theme.StorageIcon()), widget.NewLabel("10 MB"), name)
		},
		func(i widget.ListItemID, row fyne.CanvasObject) {
			disk := h.disks[i]
			parts := row.(*fyne.Container).Objects
			parts[0].(*widget.Label).SetText(disk.Name())
			parts[1].(*widget.Icon).SetResource(diskIcon(disk))
			parts[2].(*widget.Label).SetText(disk.Size())
		})
	h.list.OnSelected = func(i widget.ListItemID) {
		h.selected = h.disks[i].ID()
		h.showDetail()
	}
	h.detail = container.NewStack()
	tools := container.NewHBox(
		newIconButton("Add images…", theme.FolderOpenIcon(), func() { d.addDisks(h.window, h.showAdded) }),
		newIconButton("New…", theme.ContentAddIcon(), func() { d.newDisk(nil, h.window, h.showAdded) }),
		newIconButton("Download…", theme.DownloadIcon(), func() { d.chooseSoftware(nil, nil, h.window, h.showAdded) }),
	)
	split := container.NewHSplit(h.list, h.detail)
	split.SetOffset(0.38)
	return container.NewBorder(container.NewPadded(tools), nil, nil, nil, split)
}

func (h *homeWindow) refreshDisks() {
	h.disks = h.d.lib.Disks()
	// The diskettes first
	slices.SortStableFunc(h.disks, func(a, b library.Disk) int {
		switch {
		case a.IsDiskette == b.IsDiskette:
			return 0
		case a.IsDiskette:
			return -1
		default:
			return 1
		}
	})
	h.list.Refresh()
	at := slices.IndexFunc(h.disks, func(d library.Disk) bool { return d.ID() == h.selected })
	if at < 0 {
		h.selected = ""
		h.list.UnselectAll()
	} else {
		h.list.Select(at)
	}
	h.showDetail()
}

func (h *homeWindow) showAdded(disks []library.Disk) {
	h.tabs.SelectIndex(1)
	h.selected = disks[0].ID()
	h.refreshDisks()
	if at := slices.IndexFunc(h.disks, func(d library.Disk) bool { return d.ID() == h.selected }); at >= 0 {
		h.list.ScrollTo(at)
	}
}

func (h *homeWindow) showDetail() {
	d := h.d
	disk, there := d.lib.Disk(h.selected)
	if !there {
		h.detail.Objects = []fyne.CanvasObject{container.NewPadded(small(
			"Add disk images, of the kinds .dc42, .image and .dsk, or zip and 7z archives with some in them: with the button, or dropping them here. " +
				"They are copied for the Lisa to write on, and your files are not touched. Export a disk to have it back with what was saved on it.\n\n" +
				"New disks are blank: the Lisa asks to initialize them." + h.damaged()))}
		h.detail.Refresh()
		return
	}
	kind := "A hard disk of "
	if disk.IsDiskette {
		kind = "A diskette of "
	}
	about := kind + disk.Size()
	if disk.IsMac {
		about += ", for the Macintosh XL"
	}
	holder, held := d.lib.Holder(disk)
	if held {
		about += ". It is in " + holder.Name + ", which is on"
		if d.lib.On(holder.ID) == nil {
			about = strings.TrimSuffix(about, "is on") + "is where you left it"
		}
	} else if using := d.lib.Using(disk); len(using) > 0 {
		var names []string
		for _, s := range using {
			names = append(names, s.Name)
		}
		about += ". It is in the settings of " + strings.Join(names, ", ")
	}
	rename := newButton("Rename…", func() {
		d.askForText("Rename the disk", "Name", disk.Name(), h.window, func(name string) {
			renamed, err := d.lib.Rename(disk, name)
			if d.report(err, h.window) {
				h.selected = renamed
				d.changed()
			}
		})
	})
	remove := danger("Delete…", func() {
		d.confirm("Delete "+short(disk.Name())+"?", "What the Lisa has saved on it goes with it.", "Delete", h.window, func() {
			d.report(d.lib.Delete(disk), h.window)
			d.changed()
		})
	})
	if held {
		rename.Disable()
		remove.Disable()
	}
	buttons := []fyne.CanvasObject{
		newButton("New Lisa with it…", func() { h.newLisa(&disk) }),
		newButton("Export a copy…", func() {
			d.pickSave("Export a copy", disk.ID(), h.window, func(to string) { d.report(d.lib.Copy(disk, to), h.window) })
		}),
		newButton("Duplicate", func() {
			to := d.lib.CopyName(disk)
			if d.report(d.lib.Copy(disk, to), h.window) {
				h.selected = filepath.Base(to)
				d.changed()
			}
		}),
		rename, remove,
	}
	if s, known := softwareOf(disk); known {
		buttons = append(buttons, newButton("What to do with it", func() { d.browse(activities + s.Activity + ".md") }))
	}
	top := container.NewVBox(heading(disk.Name()), wrapped(about+"."), container.New(&flow{}, buttons...), widget.NewSeparator())
	h.detail.Objects = []fyne.CanvasObject{container.NewPadded(container.NewBorder(top, nil, nil, nil, h.contentsView(disk)))}
	h.detail.Refresh()
}

// damaged tells of the files among the disks that can not be read
func (h *homeWindow) damaged() string {
	names := h.d.lib.Damaged()
	if len(names) == 0 {
		return ""
	}
	return "\n\nThese are in the folder of the disks and can not be read, as they are damaged or are no disks: " +
		strings.Join(names, ", ") + ". File, Open the folder of the disks shows them."
}

type diskContents struct {
	Name         string
	Icons        []izlisa.DiskIcon
	Files        []izlisa.DiskFile
	Free, Blocks int
}

// contentsView is what is on a disk, as lisainfo lists it
func (h *homeWindow) contentsView(disk library.Disk) fyne.CanvasObject {
	version := disk.ID()
	if info, err := os.Stat(disk.File); err == nil {
		version += info.ModTime().String()
	}
	if h.contentsOf != version {
		h.contentsOf, h.contents = version, nil
		if data, err := bridge.DiskContents(disk.File); err == nil {
			contents := &diskContents{}
			if json.Unmarshal([]byte(data), contents) == nil {
				h.contents = contents
			}
		}
	}
	c := h.contents
	if c == nil {
		return container.NewVBox(small("It has no files of the Lisa: it is blank, or of another system."))
	}
	var about []string
	if c.Name != "" {
		about = append(about, "On the Desktop it is “"+c.Name+"”.")
	}
	about = append(about, fmt.Sprintf("%vK free of %vK.", c.Free/2, c.Blocks/2))
	icons := widget.NewTable(func() (int, int) { return len(c.Icons), 3 }, cell, func(at widget.TableCellID, o fyne.CanvasObject) {
		icon := c.Icons[at.Row]
		text := strings.Repeat("      ", icon.Depth) + icon.Name
		switch at.Col {
		case 1:
			text = icon.About
		case 2:
			text = icon.Created
		}
		o.(*widget.Label).SetText(text)
	})
	files := widget.NewTable(func() (int, int) { return len(c.Files), 4 }, cell, func(at widget.TableCellID, o fyne.CanvasObject) {
		file := c.Files[at.Row]
		o.(*widget.Label).SetText([]string{file.Name, fmt.Sprintf("%v bytes", file.Size), file.Owner, file.Modified}[at.Col])
	})
	headers := func(table *widget.Table, titles ...string) {
		table.ShowHeaderRow = true
		table.CreateHeader = cell
		table.UpdateHeader = func(at widget.TableCellID, o fyne.CanvasObject) {
			label := o.(*widget.Label)
			label.TextStyle.Bold = true
			label.SetText(titles[at.Col])
		}
	}
	headers(icons, "Name", "Kind", "Created")
	headers(files, "Name", "Size", "Icon", "Modified")
	for i, width := range []float32{200, 170, 165} {
		icons.SetColumnWidth(i, width)
	}
	for i, width := range []float32{140, 100, 140, 165} {
		files.SetColumnWidth(i, width)
	}
	tabs := container.NewAppTabs(
		container.NewTabItem(fmt.Sprintf("Icons (%v)", len(c.Icons)), icons),
		container.NewTabItem(fmt.Sprintf("Files (%v)", len(c.Files)), files))
	if len(c.Icons) == 0 {
		tabs.SelectIndex(1)
	}
	return container.NewBorder(small(strings.Join(about, " ")), nil, nil, nil, tabs)
}

func cell() fyne.CanvasObject {
	label := widget.NewLabel("")
	label.Truncation = fyne.TextTruncateEllipsis
	return label
}

// flow lays out buttons in lines, as many as fit in each
type flow struct{ width float32 }

func (f *flow) arrange(objects []fyne.CanvasObject, width float32, place func(fyne.CanvasObject, fyne.Position)) float32 {
	x, y, line := float32(0), float32(0), float32(0)
	for _, o := range objects {
		size := o.MinSize()
		if x > 0 && x+size.Width > width {
			x, y = 0, y+line+theme.Padding()
		}
		place(o, fyne.NewPos(x, y))
		x += size.Width + theme.Padding()
		line = max(line, size.Height)
	}
	return y + line
}

func (f *flow) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	f.width = size.Width
	f.arrange(objects, size.Width, func(o fyne.CanvasObject, at fyne.Position) {
		o.Move(at)
		o.Resize(o.MinSize())
	})
}

func (f *flow) MinSize(objects []fyne.CanvasObject) fyne.Size {
	width := f.width
	if width == 0 {
		width = 480
	}
	widest := float32(0)
	for _, o := range objects {
		widest = max(widest, o.MinSize().Width)
	}
	return fyne.NewSize(widest, f.arrange(objects, max(width, widest), func(fyne.CanvasObject, fyne.Position) {}))
}

// The printed pages

func (h *homeWindow) refreshPages() {
	d := h.d
	jobs := d.lib.Jobs()
	// They are drawn small from big pictures, so only when there are others
	shown := fmt.Sprint(jobs)
	if shown == h.shown {
		return
	}
	h.shown = shown
	if len(jobs) == 0 {
		h.pages.Objects = []fyne.CanvasObject{container.NewPadded(small(
			"Nothing has been printed. The Lisas have an ImageWriter on the serial port B, for Preferences to be told of: what it prints comes here."))}
		h.pages.Refresh()
		return
	}
	// The last job is likely the one it is opened for, unless some were ticked by
	// hand. What is not there any more is forgotten.
	there := map[string]bool{}
	isNew := false
	for _, job := range jobs {
		for _, page := range job.Pages {
			there[page] = h.ticked[page]
			if _, known := h.ticked[page]; !known {
				isNew = true
			}
		}
	}
	h.ticked = there
	if isNew && !h.tickedByHand {
		for page := range h.ticked {
			h.ticked[page] = slices.Contains(jobs[0].Pages, page)
		}
	}
	list := container.NewVBox()
	for _, job := range jobs {
		list.Add(heading(job.Printed.Format("2 January 2006, 15:04")))
		grid := container.NewGridWrap(fyne.NewSize(130, 200))
		for i, page := range job.Pages {
			picture := canvas.NewImageFromImage(thumbnail(page))
			picture.FillMode = canvas.ImageFillContain
			tick := widget.NewCheck(fmt.Sprintf("Page %v", i+1), nil)
			tick.SetChecked(h.ticked[page])
			tick.OnChanged = func(on bool) { h.ticked[page], h.tickedByHand = on, true }
			look := newButton("", func() { d.openFile(page) })
			look.Importance = widget.LowImportance
			grid.Add(container.NewBorder(nil, tick, nil, nil, container.NewStack(look, container.NewPadded(picture))))
		}
		list.Add(grid)
	}
	ticked := func(action func([]string)) func() {
		return func() {
			var pages []string
			for page, on := range h.ticked {
				if on {
					pages = append(pages, page)
				}
			}
			slices.Sort(pages)
			if len(pages) == 0 {
				tell("Printed pages", "Tick some page first.", h.window)
				return
			}
			action(pages)
		}
	}
	name := func() string { return "izlisa " + time.Now().Format("2006-01-02 15.04.05") + ".pdf" }
	tools := container.NewHBox(
		newIconButton("Open as PDF", theme.DocumentPrintIcon(), ticked(func(pages []string) {
			if d.temporary == "" {
				folder, err := os.MkdirTemp("", "izlisa")
				if !d.report(err, h.window) {
					return
				}
				d.temporary = folder
			}
			file := filepath.Join(d.temporary, name())
			if d.report(library.SavePDF(pages, file), h.window) {
				d.openFile(file)
			}
		})),
		newIconButton("Save as PDF…", theme.DocumentSaveIcon(), ticked(func(pages []string) {
			d.pickSave("Save as PDF", name(), h.window, func(file string) {
				if d.report(library.SavePDF(pages, file), h.window) {
					// It is for anybody the user gives it to
					os.Chmod(file, 0o644)
				}
			})
		})),
		newIconButton("Delete…", theme.DeleteIcon(), ticked(func(pages []string) {
			d.confirm("Delete "+count(len(pages), "page", "pages")+"?", "They can not be had back.", "Delete", h.window, func() {
				for _, page := range pages {
					d.report(os.Remove(page), h.window)
				}
				h.refreshPages()
			})
		})),
		small("Open it as a PDF to print it."),
	)
	h.pages.Objects = []fyne.CanvasObject{container.NewBorder(container.NewPadded(tools), nil, nil, nil, container.NewVScroll(container.NewPadded(list)))}
	h.pages.Refresh()
}

func thumbnail(page string) image.Image {
	small := image.NewGray(image.Rect(0, 0, 240, 330))
	draw.Draw(small, small.Rect, image.White, image.Point{}, draw.Src)
	file, err := os.Open(page)
	if err != nil {
		return small
	}
	defer file.Close()
	if big, err := png.Decode(file); err == nil {
		draw.ApproxBiLinear.Scale(small, small.Rect, big, big.Bounds(), draw.Src, nil)
	}
	return small
}
