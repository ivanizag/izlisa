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
	"slices"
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

// nameOf is what a disk is called, by its file
func nameOf(file string) string {
	return strings.TrimSuffix(filepath.Base(file), filepath.Ext(file))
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

// isOpen tells if a window is still there to show something on it
func (d *desk) isOpen(window fyne.Window) bool {
	return slices.Contains(d.app.Driver().AllWindows(), window)
}

// report tells of an error if there is one
func (d *desk) report(err error, window fyne.Window) bool {
	if err != nil && !errors.Is(err, bridge.ErrCancelled) {
		d.showError(err, window)
	}
	return err == nil
}

func (d *desk) confirm(title, text, yes string, window fyne.Window, action func()) {
	question := newBox(title, wrapped(text), window)
	question.answers(
		newButton("Cancel", question.Hide),
		danger(yes, func() { question.Hide(); action() }),
	)
	question.Resize(fyne.NewSize(460, 180))
	question.Show()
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
		tell("The computer could not open it", "There may be no application for it. It is:\n\n"+text, d.front())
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

// front is the window in use, or the one with everything
func (d *desk) front() fyne.Window {
	if d.used != nil && d.isOpen(d.used) {
		return d.used
	}
	return d.showHome()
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

func (d *desk) pickFiles(title string, window fyne.Window, several bool, patterns []string, picked func([]string)) {
	options := d.asking(title, window)
	if options == nil {
		return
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
		var files []string
		var err error
		if several {
			files, err = zenity.SelectFileMultiple(options...)
		} else {
			var file string
			file, err = zenity.SelectFile(options...)
			files = []string{file}
		}
		fyne.Do(d.unlessEnded(func() {
			d.picking = false
			switch {
			case err == nil:
				picked(files)
			case !errors.Is(err, zenity.ErrCanceled):
				open := dialog.NewFileOpen(func(file fyne.URIReadCloser, err error) {
					if err == nil && file != nil {
						file.Close()
						picked(paths([]fyne.URI{file.URI()}))
					}
				}, window)
				if patterns != nil {
					var extensions []string
					for _, pattern := range patterns {
						extensions = append(extensions, strings.TrimPrefix(pattern, "*"))
					}
					open.SetFilter(storage.NewExtensionFileFilter(extensions))
				}
				open.Show()
			}
		}))
	}()
}

func (d *desk) pickSave(title, name string, window fyne.Window, picked func(string)) {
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
		d.confirm("Replace "+short(filepath.Base(file))+"?", "There is one with that name already in "+filepath.Dir(file)+".",
			"Replace", window, func() { picked(file) })
	}
	options := d.asking(title, window)
	if options == nil {
		return
	}
	d.pickers.Add(1)
	go func() {
		defer d.pickers.Done()
		suggested := name
		if home, err := os.UserHomeDir(); err == nil {
			suggested = filepath.Join(home, name)
		}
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
func (d *desk) busy(title, text string, window fyne.Window, howMuch func() float64, cancel func(), work func() error, done func()) {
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
	box := newBox(title, container.NewVBox(widget.NewLabel(text), bar), window)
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
		fyne.Do(func() {
			close(stop)
			timer.Stop()
			box.Hide()
			d.changed()
			at := window
			if err != nil && !d.isOpen(window) {
				at = d.front()
			}
			d.report(err, at)
			done()
		})
	}()
}

// The disks

func (d *desk) addDisks(window fyne.Window, added func([]library.Disk)) {
	d.pickFiles("Add disk images", window, true, diskPatterns, func(files []string) {
		d.importFiles(files, window, added)
	})
}

func (d *desk) importFiles(files []string, window fyne.Window, added func([]library.Disk)) {
	if len(files) == 0 {
		return
	}
	var disks []library.Disk
	d.busy("Adding disks", "They are copied, and your files are not touched", window, nil, nil, func() (err error) {
		disks, err = d.lib.Import(files)
		return err
	}, func() {
		if len(disks) > 0 {
			added(disks)
		}
	})
}

// newDisk makes an empty disk. With kinds only diskettes, or only hard disks,
// are offered.
func (d *desk) newDisk(kinds *bool, window fyne.Window, added func([]library.Disk)) {
	const diskette, five, ten = "Diskette, 400K", "Hard disk, 5 MB", "Hard disk, 10 MB"
	sizes := map[string]int{diskette: 400, five: 5 * 1024, ten: 10 * 1024}
	options := []string{diskette, five, ten}
	chosen := diskette
	if kinds != nil && *kinds {
		options = options[:1]
	} else if kinds != nil {
		options, chosen = options[1:], ten
	}
	name := newLine("Untitled")
	size := widget.NewRadioGroup(options, nil)
	size.Required = true
	size.SetSelected(chosen)
	form := newBox("New empty disk", widget.NewForm(widget.NewFormItem("Name", name), widget.NewFormItem("Kind", size)), window)
	form.answers(newButton("Cancel", form.Hide), primary("Create", func() {
		form.Hide()
		disk, err := d.lib.Create(name.Text, sizes[size.Selected])
		if d.report(err, window) {
			d.changed()
			added([]library.Disk{disk})
		}
	}))
	form.Resize(fyne.NewSize(420, 260))
	form.Show()
	window.Canvas().Focus(name)
	name.TypedShortcut(&fyne.ShortcutSelectAll{})
}

/*
chooser is what a disk is chosen for. All of the kind are shown, and the ones
that can not be chosen say why: a list without them looks like they are lost.
*/
type chooser struct {
	title     string
	diskettes bool
	setup     library.Setup
	window    fyne.Window

	// whyNot is why one can not be chosen, or nothing
	whyNot func(library.Disk) string
	chosen func(library.Disk)
	// elsewhere takes what was downloaded that goes in another place, if there
	// is one for it
	elsewhere func([]library.Disk)
}

func (d *desk) chooseDisk(c chooser) {
	whyNot := func(disk library.Disk) string {
		if c.whyNot != nil {
			if why := c.whyNot(disk); why != "" {
				return why
			}
		}
		if !disk.Fits(c.setup) {
			return "for the Macintosh XL"
		}
		if holder, held := d.lib.Holder(disk); held {
			return "in " + holder.Name
		}
		return ""
	}
	var box *box
	added := func(disks []library.Disk) {
		var right []library.Disk
		for _, disk := range disks {
			if disk.IsDiskette == c.diskettes && disk.Fits(c.setup) {
				right = append(right, disk)
			}
		}
		switch {
		case len(right) == 1:
			c.chosen(right[0])
		case len(right) > 1:
			d.chooseDisk(c)
		case c.elsewhere != nil && disks[0].Fits(c.setup):
			c.elsewhere(disks)
		default:
			tell("Added to your disks", "None of them fits here.", c.window)
		}
	}

	var can, not []library.Disk
	for _, disk := range d.lib.Disks() {
		if disk.IsDiskette != c.diskettes {
			continue
		}
		if whyNot(disk) == "" {
			can = append(can, disk)
		} else {
			not = append(not, disk)
		}
	}
	rows := container.NewVBox()
	for _, disk := range append(can, not...) {
		text := disk.Name() + "  ·  " + disk.Size()
		why := whyNot(disk)
		if why != "" {
			text += "  ·  " + why
		}
		row := newIconButton(text, diskIcon(disk), func() { box.Hide(); c.chosen(disk) })
		row.Alignment = widget.ButtonAlignLeading
		row.Importance = widget.LowImportance
		if why != "" {
			row.Disable()
		}
		rows.Add(row)
	}
	if len(rows.Objects) == 0 {
		rows.Add(small("There are none yet: add them from your files, make an empty one or download some."))
	}
	another := func(label string, icon fyne.Resource, action func()) fyne.CanvasObject {
		return newIconButton(label, icon, func() { box.Hide(); action() })
	}
	more := container.NewHBox(
		another("From your files…", theme.FolderOpenIcon(), func() { d.addDisks(c.window, added) }),
		another("New disk…", theme.ContentAddIcon(), func() { d.newDisk(&c.diskettes, c.window, added) }),
		another("Download…", theme.DownloadIcon(), func() {
			var only *bool
			if c.elsewhere == nil {
				only = &c.diskettes
			}
			d.chooseSoftware(only, &c.setup, c.window, added)
		}),
	)
	box = newNote(c.title, "Cancel", container.NewBorder(nil, more, nil, nil, container.NewVScroll(rows)), c.window)
	box.Resize(fyne.NewSize(560, 460))
	box.Show()
}

func diskIcon(disk library.Disk) fyne.Resource {
	return kindIcon(disk.IsDiskette)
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
func (d *desk) chooseSoftware(only *bool, setup *library.Setup, window fyne.Window, added func([]library.Disk)) {
	here := map[string]bool{}
	for _, disk := range d.lib.Disks() {
		here[disk.Name()] = true
	}
	var box *box
	list := container.NewVBox()
	group := ""
	for _, s := range catalogue() {
		if s.Group != group {
			group = s.Group
			list.Add(heading(group))
		}
		missing := false
		for _, name := range s.Disks {
			missing = missing || !here[name]
		}
		why := ""
		switch {
		case !missing:
			why = "In your disks"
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
			d.download(s, window, added)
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
	box = newNote("Software to download", "Close", container.NewBorder(nil, note, nil, nil, container.NewVScroll(list)), window)
	box.Resize(fyne.NewSize(680, 540))
	box.Show()
}

func (d *desk) download(s software, window fyne.Window, added func([]library.Disk)) {
	if d.downloading != "" {
		d.showError(errors.New(d.downloading+" is being downloaded. Wait for it, or cancel it"), window)
		return
	}
	d.downloading = s.Name
	d.downloads.Add(1)
	var disks []library.Disk
	d.busy("Downloading "+s.Name, library.SizeOf(s.DownloadKb)+", from "+s.from(), window,
		func() float64 { return float64(bridge.DownloadedKb()) / float64(s.DownloadKb) }, bridge.CancelDownloads,
		func() (err error) {
			defer d.downloads.Done()
			disks, err = d.lib.Download(s.Name)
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
