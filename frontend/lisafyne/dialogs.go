package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/ncruces/zenity"

	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
	"github.com/ivanizag/izlisa/frontend/shared/claim"
)

// What the windows are made of

func wrapped(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

// small is a text less important than the ones around it
func small(text string) fyne.CanvasObject {
	rich := widget.NewRichText(&widget.TextSegment{Text: text, Style: widget.RichTextStyle{
		ColorName: theme.ColorNamePlaceHolder, SizeName: theme.SizeNameText,
	}})
	rich.Wrapping = fyne.TextWrapWord
	return rich
}

// heading is in as many lines as it takes: a long name would have the window grow
// to show it
func heading(text string) *widget.Label {
	label := widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	label.Wrapping = fyne.TextWrapWord
	return label
}

// short is a name cut to fit in a button or in a title
func short(name string) string {
	const most = 32
	if runes := []rune(name); len(runes) > most {
		return strings.TrimSpace(string(runes[:most-1])) + "…"
	}
	return name
}

// sentence is what an error says, to begin a text with
func sentence(err error) string {
	text := err.Error()
	first, size := utf8.DecodeRuneInString(text)
	if word, _, _ := strings.Cut(text, " "); size == 0 || strings.ContainsAny(word, "./\\") {
		// It begins with a file or an address, which are as they are
		return text
	}
	return string(unicode.ToUpper(first)) + text[size:]
}

func primary(label string, action func()) *button {
	button := newButton(label, action)
	button.Importance = widget.HighImportance
	return button
}

func danger(label string, action func()) *button {
	button := newButton(label, action)
	button.Importance = widget.DangerImportance
	return button
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%v %v", n, many)
}

func paths(files []fyne.URI) []string {
	var all []string
	for _, file := range files {
		if file.Scheme() == "file" {
			all = append(all, filepath.FromSlash(file.Path()))
		}
	}
	return all
}

func (d *desk) showError(err error, window fyne.Window) {
	box := newNote("izlisa", "Close", container.NewVScroll(wrapped(sentence(err))), window)
	box.Resize(fyne.NewSize(480, 240))
	box.Show()
}

// report tells of an error if there is one, over the window of the Lisas
func (d *desk) report(err error) bool { return d.reportOn(err, d.window) }

func (d *desk) reportOn(err error, window fyne.Window) bool {
	if err != nil && !errors.Is(err, bridge.ErrCancelled) {
		d.showError(err, window)
	}
	return err == nil
}

// confirm asks before what loses something
func (d *desk) confirm(title, text, yes string, action func()) *box {
	return d.confirmOn(d.window, title, text, yes, action)
}

func (d *desk) confirmOn(window fyne.Window, title, text, yes string, action func()) *box {
	question := newBox(title, wrapped(text), window)
	question.answers(
		newButton("Cancel", question.Hide),
		danger(yes, func() { question.Hide(); action() }),
	)
	question.Resize(fyne.NewSize(460, 180))
	question.Show()
	return question
}

// askForText asks for a line, and gives it with nothing around
func (d *desk) askForText(title, label, current string, window fyne.Window, given func(string)) {
	entry := newLine(current)
	form := newBox(title, widget.NewForm(widget.NewFormItem(label, entry)), window)
	form.answers(newButton("Cancel", form.Hide), primary("OK", func() {
		text := strings.TrimSpace(entry.Text)
		if text == "" {
			// There is nothing to do with it: it is asked for again
			entry.SetText(current)
			window.Canvas().Focus(entry)
			return
		}
		form.Hide()
		given(text)
	}))
	form.Resize(fyne.NewSize(420, 170))
	form.Show()
	window.Canvas().Focus(entry)
	entry.TypedShortcut(&fyne.ShortcutSelectAll{})
}

func (d *desk) browse(page string) {
	if address, err := url.Parse(page); err == nil {
		d.show(address)
	}
}

// show has the computer open something, and tells if it does not know how
func (d *desk) show(address *url.URL) {
	failed := func(err error) {
		fmt.Fprintln(os.Stderr, "Error:", err)
		text := address.String()
		if address.Scheme == "file" {
			text = filepath.FromSlash(address.Path)
		}
		tell("The computer could not open it", "There may be no application for it. It is:\n\n"+text, d.window)
	}
	if runtime.GOOS != "linux" {
		if err := d.app.OpenURL(address); err != nil {
			failed(err)
		}
		return
	}
	// Fyne does not wait for it, which is what tells
	opening := exec.Command("xdg-open", address.String())
	if err := opening.Start(); err != nil {
		failed(err)
		return
	}
	go func() {
		if err := opening.Wait(); err != nil {
			fyne.Do(d.unlessEnded(func() { failed(err) }))
		}
	}()
}

// openFile has the computer show a file, or a folder, with what it has for it
func (d *desk) openFile(name string) {
	d.browse(storage.NewFileURI(name).String())
}

// The files of the user. They are asked for in the way of the system, and with
// the dialogs of Fyne where there is none: Linux needs zenity for it.

const diskFiles = "Disk images and archives"

var diskPatterns = []string{"*.dc42", "*.image", "*.dsk", "*.img", "*.bin", "*.raw", "*.zip", "*.7z"}

// asking are the options for a dialog of the system that belongs to a window and
// goes with the application, or nothing if there is one already
func (d *desk) asking(title string, window fyne.Window) []zenity.Option {
	if d.picking {
		return nil
	}
	d.picking = true
	options := []zenity.Option{zenity.Title(title), zenity.Context(d.running)}
	if native, ok := window.(driver.NativeWindow); ok {
		native.RunNative(func(context any) {
			if owner := ownerOf(context); owner != nil {
				options = append(options, zenity.Attach(owner), zenity.Modal())
			}
		})
	}
	return options
}

// folder is where the dialogs begin: where the last file was, and at first the
// documents
func (d *desk) folder() string {
	if last := d.app.Preferences().String("folder"); isFolder(last) {
		return last
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "."
	}
	if documents := filepath.Join(home, "Documents"); isFolder(documents) {
		return documents
	}
	return home
}

// inside is what to give the dialog of the system for it to show a folder. That
// of Linux shows the one with the file it is given, be it a folder or not.
func inside(folder string) string {
	if runtime.GOOS == "linux" {
		entries, _ := os.ReadDir(folder)
		for _, entry := range entries {
			if !strings.HasPrefix(entry.Name(), ".") {
				return filepath.Join(folder, entry.Name())
			}
		}
	}
	return folder + string(filepath.Separator)
}

func (d *desk) remember(folder string) { d.app.Preferences().SetString("folder", folder) }

// pickFiles asks for a file that is there
func (d *desk) pickFiles(title string, window fyne.Window, patterns []string, given func(string)) {
	options := d.asking(title, window)
	if options == nil {
		return
	}
	options = append(options, zenity.Filename(inside(d.folder())))
	picked := func(file string) {
		d.remember(filepath.Dir(file))
		given(file)
	}
	d.pickers.Add(1)
	go func() {
		defer d.pickers.Done()
		if patterns != nil {
			options = append(options, zenity.FileFilters{
				{Name: diskFiles, Patterns: patterns, CaseFold: true},
				{Name: "All the files", Patterns: []string{"*"}},
			})
		}
		file, err := zenity.SelectFile(options...)
		fyne.Do(d.unlessEnded(func() {
			d.picking = false
			switch {
			case err == nil:
				picked(file)
			case !errors.Is(err, zenity.ErrCanceled):
				open := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
					if err == nil && file != nil {
						file.Close()
						picked(paths([]fyne.URI{file.URI()})[0])
					}
				}, window)
				if patterns != nil {
					var extensions []string
					for _, pattern := range patterns {
						extensions = append(extensions, strings.TrimPrefix(pattern, "*"))
					}
					open.SetFilter(storage.NewExtensionFileFilter(extensions))
				}
				if at, err := storage.ListerForURI(storage.NewFileURI(d.folder())); err == nil {
					open.SetLocation(at)
				}
				open.Show()
			}
		}))
	}()
}

// pickFolder asks where to put some files
func (d *desk) pickFolder(title string, given func(string)) {
	options := d.asking(title, d.window)
	if options == nil {
		return
	}
	options = append(options, zenity.Directory(), zenity.Filename(d.folder()+string(filepath.Separator)))
	picked := func(folder string) {
		d.remember(folder)
		given(folder)
	}
	d.pickers.Add(1)
	go func() {
		defer d.pickers.Done()
		folder, err := zenity.SelectFile(options...)
		fyne.Do(d.unlessEnded(func() {
			d.picking = false
			switch {
			case err == nil:
				picked(folder)
			case !errors.Is(err, zenity.ErrCanceled):
				open := dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
					if err == nil && folder != nil {
						picked(paths([]fyne.URI{folder})[0])
					}
				}, d.window)
				open.SetTitleText(title)
				if at, err := storage.ListerForURI(storage.NewFileURI(d.folder())); err == nil {
					open.SetLocation(at)
				}
				open.Show()
			}
		}))
	}()
}

// pickSave asks for a file to make, or to replace
func (d *desk) pickSave(title, name string, window fyne.Window, given func(string)) {
	picked := func(file string) {
		d.remember(filepath.Dir(file))
		given(file)
	}
	// save makes sure of the extension, and of what is there already if nobody
	// has asked about that name
	save := func(file string, asked bool) {
		if filepath.Ext(file) == "" {
			file += filepath.Ext(name)
			asked = false
		}
		if _, err := os.Stat(file); err != nil || asked {
			picked(file)
			return
		}
		d.confirmOn(window, "Replace "+short(filepath.Base(file))+"?", "There is one with that name already in "+filepath.Dir(file)+".",
			"Replace", func() { picked(file) })
	}
	options := d.asking(title, window)
	if options == nil {
		return
	}
	suggested := filepath.Join(d.folder(), name)
	d.pickers.Add(1)
	go func() {
		defer d.pickers.Done()
		file, err := zenity.SelectFileSave(append(options, zenity.Filename(suggested), zenity.ConfirmOverwrite())...)
		fyne.Do(d.unlessEnded(func() {
			d.picking = false
			switch {
			case err == nil:
				save(file, true)
			case !errors.Is(err, zenity.ErrCanceled):
				// The dialog of Fyne to save empties the file before anything can
				// be told of it, so it is only asked for the folder
				folders := dialog.NewFolderOpen(func(folder fyne.ListableURI, err error) {
					if err != nil || folder == nil {
						return
					}
					d.askForText(title, "Name", name, window, func(name string) {
						if name = filepath.Base(name); name != "." {
							save(filepath.Join(paths([]fyne.URI{folder})[0], name), false)
						}
					})
				}, window)
				folders.SetTitleText(title + ": the folder")
				folders.Show()
			}
		}))
	}()
}

// busy shows that something is being done until it is, with how much if it is
// known, and then calls back. It can be cancelled if there is a way to.
func (d *desk) busy(title, text string, howMuch func() float64, cancel func(), work func() error, done func()) {
	stop := make(chan struct{})
	var bar fyne.CanvasObject
	if howMuch == nil {
		bar = widget.NewProgressBarInfinite()
	} else {
		progress := widget.NewProgressBar()
		bar = progress
		go func() {
			for {
				select {
				case <-stop:
					return
				case <-time.After(200 * time.Millisecond):
					fyne.Do(func() { progress.SetValue(min(howMuch(), 1)) })
				}
			}
		}()
	}
	box := newBox(title, container.NewVBox(widget.NewLabel(text), bar), d.window)
	if cancel != nil {
		box.answers(newButton("Cancel", cancel))
	}
	box.Resize(fyne.NewSize(420, 150))
	// What is done at once shows nothing
	timer := time.AfterFunc(150*time.Millisecond, func() {
		fyne.Do(func() {
			select {
			case <-stop:
			default:
				box.Show()
			}
		})
	})
	go func() {
		err := work()
		fyne.Do(d.unlessEnded(func() {
			close(stop)
			timer.Stop()
			box.Hide()
			d.report(err)
			done()
		}))
	}()
}

// The disks

/*
useFile looks at a file of the user that may be a disk, or an archive with some,
which the Lisa can not write on: they are taken out of it first.
*/
func (d *desk) useFile(file string, use func(library.Disk)) {
	if !library.IsArchive(file) {
		if disk, err := d.lib.Disk(file); d.report(err) {
			use(disk)
		}
		return
	}
	d.extract(file, func(disks []library.Disk) { d.chooseAmong(disks, use) })
}

func (d *desk) extract(archive string, extracted func([]library.Disk)) {
	question := newBox("It is an archive", wrapped(
		"The Lisa writes on its disks, so they have to be taken out of "+filepath.Base(archive)+" first. The archive stays as it is."), d.window)
	question.answers(newButton("Cancel", question.Hide), primary("Extract to…", func() {
		question.Hide()
		d.pickFolder("Extract the disks to", func(folder string) {
			var disks []library.Disk
			d.busy("Extracting", "From "+filepath.Base(archive), nil, nil, func() (err error) {
				disks, err = d.lib.Extract(archive, folder)
				return err
			}, func() {
				if len(disks) > 0 {
					extracted(disks)
				}
			})
		})
	}))
	question.Resize(fyne.NewSize(460, 200))
	question.Show()
}

// chooseAmong asks for one of some disks, if they are several
func (d *desk) chooseAmong(disks []library.Disk, chosen func(library.Disk)) {
	if len(disks) == 1 {
		chosen(disks[0])
		return
	}
	var box *box
	rows := container.NewVBox()
	for _, disk := range disks {
		row := newIconButton(disk.Name()+"  ·  "+disk.Size(), kindIcon(disk.IsDiskette), func() { box.Hide(); chosen(disk) })
		row.Alignment = widget.ButtonAlignLeading
		row.Importance = widget.LowImportance
		rows.Add(row)
	}
	box = newNote("Which one?", "Cancel", container.NewVScroll(rows), d.window)
	box.Resize(fyne.NewSize(480, 420))
	box.Show()
}

/*
place is where a disk is to go in a Lisa: its drive or a place for a hard disk.
*/
type place struct {
	diskettes bool
	setup     library.Setup
	chosen    func(library.Disk)
	// elsewhere takes what was downloaded that is of the other kind, if there is
	// something to do with it
	elsewhere func([]library.Disk)
}

// whyNot is why a disk can not go in a place, or nothing
func (d *desk) whyNot(disk library.Disk, p place) error {
	switch {
	case disk.IsDiskette && !p.diskettes:
		return fmt.Errorf("“%v” is a diskette, and this is the place of a hard disk", disk.Name())
	case !disk.IsDiskette && p.diskettes:
		return fmt.Errorf("“%v” is a hard disk, and it does not go in the drive: connect it in the settings", disk.Name())
	case !disk.Fits(p.setup):
		return fmt.Errorf("“%v” is for the Macintosh XL", disk.Name())
	case d.lib.IsTaken(disk.File):
		return fmt.Errorf("“%v” %w", disk.Name(), claim.ErrTaken)
	}
	return nil
}

func (d *desk) putIn(p place, disk library.Disk) {
	if d.report(d.whyNot(disk, p)) {
		p.chosen(disk)
	}
}

func (d *desk) fromFile(p place) {
	title := "Choose a hard disk"
	if p.diskettes {
		title = "Choose a diskette"
	}
	d.pickFiles(title, d.window, diskPatterns, func(file string) {
		d.useFile(file, func(disk library.Disk) { d.putIn(p, disk) })
	})
}

func (d *desk) fromSoftware(p place) {
	var only *bool
	if p.elsewhere == nil {
		only = &p.diskettes
	}
	d.chooseSoftware(only, &p.setup, func(disks []library.Disk) {
		var right []library.Disk
		for _, disk := range disks {
			if d.whyNot(disk, p) == nil {
				right = append(right, disk)
			}
		}
		if len(right) > 0 {
			d.chooseAmong(right, p.chosen)
		} else if p.elsewhere != nil {
			p.elsewhere(disks)
		}
	})
}

// ways are those of having a disk for a place, for a menu
func (d *desk) ways(p place) []*fyne.MenuItem {
	return []*fyne.MenuItem{
		fyne.NewMenuItem("Choose a file…", func() { d.fromFile(p) }),
		fyne.NewMenuItem("New blank disk…", func() { d.newDisk(&p.diskettes, p.chosen) }),
		fyne.NewMenuItem("Download software…", func() { d.fromSoftware(p) }),
	}
}

// findDisk asks for a disk that is not where it was
func (d *desk) findDisk(missing string, setup library.Setup, found func(library.Disk)) {
	diskette := missing == setup.Diskette || missing == setup.NextDiskette
	d.pickFiles("Find "+filepath.Base(missing), d.window, diskPatterns, func(file string) {
		d.useFile(file, func(disk library.Disk) { d.putIn(place{diskettes: diskette, setup: setup, chosen: found}, disk) })
	})
}

// newDisk makes a blank disk, for the Lisa to initialize. With kinds it is only a
// diskette, or only a hard disk.
func (d *desk) newDisk(kinds *bool, made func(library.Disk)) {
	save := func(sizeKb int) {
		d.pickSave("New blank disk", "Untitled.dc42", d.window, func(file string) {
			disk, err := d.lib.Create(file, sizeKb)
			if d.report(err) {
				made(disk)
			}
		})
	}
	if kinds != nil && *kinds {
		save(400)
		return
	}
	const diskette, five, ten = "Diskette, 400K", "Hard disk, 5 MB", "Hard disk, 10 MB"
	sizes := map[string]int{diskette: 400, five: 5 * 1024, ten: 10 * 1024}
	options, chosen := []string{diskette, five, ten}, diskette
	if kinds != nil {
		options, chosen = options[1:], ten
	}
	size := widget.NewRadioGroup(options, nil)
	size.Required = true
	size.SetSelected(chosen)
	form := newBox("New blank disk", container.NewVBox(size, small("The Lisa asks to initialize it.")), d.window)
	form.answers(newButton("Cancel", form.Hide), primary("Save as…", func() {
		form.Hide()
		save(sizes[size.Selected])
	}))
	form.Resize(fyne.NewSize(420, 240))
	form.Show()
}

func kindIcon(diskette bool) fyne.Resource {
	if diskette {
		return theme.DocumentSaveIcon()
	}
	return theme.StorageIcon()
}

// The software to download

type software struct {
	Name, Group, About string
	Disks              []string
	IsDiskette, IsMac  bool
	SizeKb             int
	Activity           string
	Source, SourceURL  string
	DownloadKb         int
}

// catalogue is all there is to download, which the bridge knows
func catalogue() []software {
	var all []software
	if list, err := bridge.Catalogue(); err == nil {
		json.Unmarshal([]byte(list), &all)
	}
	return all
}

func softwareNamed(name string) software {
	for _, s := range catalogue() {
		if s.Name == name {
			return s
		}
	}
	return software{}
}

// softwareOf is what a disk was downloaded as, told by its name
func softwareOf(disk library.Disk) (software, bool) {
	for _, s := range catalogue() {
		for _, name := range s.Disks {
			if name == disk.Name() {
				return s, true
			}
		}
	}
	return software{}, false
}

// from is its source inside a sentence
func (s software) from() string {
	if after, is := strings.CutPrefix(s.Source, "The "); is {
		return "the " + after
	}
	return s.Source
}

func (s software) size() string {
	size := library.SizeOf(s.SizeKb)
	if len(s.Disks) > 1 {
		return fmt.Sprintf("%v diskettes of %v", len(s.Disks), size)
	}
	if s.IsDiskette {
		return "a diskette of " + size
	}
	return "a hard disk of " + size
}

// chooseSoftware shows all there is to download, for a place of one kind of disk
// or for any, and for a Lisa or for none
func (d *desk) chooseSoftware(only *bool, setup *library.Setup, added func([]library.Disk)) {
	var box *box
	list := container.NewVBox()
	group := ""
	for _, s := range catalogue() {
		if s.Group != group {
			group = s.Group
			list.Add(heading(group))
		}
		why := ""
		switch {
		case setup != nil && s.IsMac && !setup.IsMac():
			why = "For the Macintosh XL"
		case setup != nil && !s.IsMac && setup.IsMac():
			why = "Not for the Macintosh XL"
		case only != nil && *only && !s.IsDiskette:
			why = "A hard disk, to be added in the settings"
		case only != nil && !*only && s.IsDiskette:
			why = "A diskette, for the drive"
		}
		get := newIconButton("Download", theme.DownloadIcon(), func() {
			box.Hide()
			d.download(s, added)
		})
		about := s.About + ". It is " + s.size() + ", from " + s.from() + "."
		if why != "" {
			get.Disable()
			about += " " + why + "."
		}
		page := newIconButton("", theme.HelpIcon(), func() { d.browse(activities + s.Activity + ".md") })
		source := newIconButton("", theme.InfoIcon(), func() { d.browse(s.SourceURL) })
		list.Add(container.NewBorder(nil, nil, widget.NewIcon(kindIcon(s.IsDiskette)),
			container.NewVBox(container.NewHBox(page, source, get)),
			container.NewVBox(widget.NewLabel(s.Name), small(about))))
	}
	note := small("The question mark opens what to do with it, step by step, and the i where it comes from.")
	box = newNote("Software to download", "Close", container.NewBorder(nil, note, nil, nil, container.NewVScroll(list)), d.window)
	box.Resize(fyne.NewSize(680, 540))
	box.Show()
}

/*
download asks where to save some software and gets it. It can be there from
another time, and used again.
*/
func (d *desk) download(s software, added func([]library.Disk)) {
	if d.downloading != "" {
		d.report(errors.New(d.downloading + " is being downloaded. Wait for it, or cancel it"))
		return
	}
	d.pickFolder("Where to save "+s.Name, func(folder string) {
		here := d.lib.Find(folder, s.Disks)
		if here == nil {
			d.downloadTo(folder, s, added)
			return
		}
		question := newBox(short(s.Name)+" is there already", wrapped(
			"Those in "+folder+" may have been written on since they were downloaded. Downloaded again, the new ones get other names."), d.window)
		question.answers(
			newButton("Cancel", question.Hide),
			newButton("Download again", func() { question.Hide(); d.downloadTo(folder, s, added) }),
			primary("Use what is there", func() { question.Hide(); added(here) }),
		)
		question.Resize(fyne.NewSize(500, 220))
		question.Show()
	})
}

func (d *desk) downloadTo(folder string, s software, added func([]library.Disk)) {
	d.downloading = s.Name
	d.downloads.Add(1)
	var disks []library.Disk
	d.busy("Downloading "+s.Name, library.SizeOf(s.DownloadKb)+", from "+s.from(),
		func() float64 { return float64(bridge.DownloadedKb()) / float64(s.DownloadKb) }, bridge.CancelDownloads,
		func() (err error) {
			defer d.downloads.Done()
			disks, err = d.lib.Download(s.Name, folder)
			return err
		}, func() {
			d.downloading = ""
			if len(disks) > 0 {
				added(disks)
			}
		})
}

// spacer fills what is left of a line
func spacer() fyne.CanvasObject { return layout.NewSpacer() }
