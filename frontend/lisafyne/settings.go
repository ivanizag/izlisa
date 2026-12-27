package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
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

// settings is the dialog with the settings of a Lisa. Nothing is changed until
// they are saved, and with a new one there is no Lisa until then.
type settings struct {
	d       *desk
	was     library.Setup
	setup   library.Setup
	isNew   bool
	content *fyne.Container
	box     *box
}

var keyboards = []struct{ option, name string }{
	{"us", "United States"}, {"uk", "United Kingdom"}, {"ca-fr", "Canada, in French"}, {"dk", "Danish"},
	{"nl", "Dutch"}, {"fr", "French"}, {"de", "German"}, {"it", "Italian"}, {"es", "Spanish"},
	{"se", "Swedish"}, {"ch-fr", "Swiss, in French"}, {"ch-de", "Swiss, in German"},
}

func (d *desk) showSettings(setup library.Setup, isNew bool) {
	s := &settings{d: d, was: setup, setup: setup, isNew: isNew, content: container.NewVBox()}
	title, save := "Settings of "+short(setup.Name), "Save"
	if isNew {
		title, save = "New Lisa", "Create"
	}
	s.refresh()
	s.box = newBox(title, container.NewVScroll(container.NewPadded(s.content)), d.window)
	s.box.answers(newButton("Cancel", s.box.Hide), primary(save, s.save))
	s.box.Resize(fyne.NewSize(680, 760).Min(d.window.Canvas().Size().SubtractWidthHeight(40, 40)))
	s.box.Show()
}

// check tells what can not be of what is typed
func (s *settings) check() error {
	s.setup.Name, s.setup.Serial = strings.TrimSpace(s.setup.Name), strings.TrimSpace(s.setup.Serial)
	var errs []error
	switch name := s.setup.Name; {
	case name == "":
		errs = append(errs, errors.New("a Lisa needs a name"))
	case (s.isNew || name != s.was.Name) && s.d.lib.FreeName(name) != name:
		errs = append(errs, errors.New("there is another Lisa named "+name))
	}
	if s.setup.Serial != "" {
		if err := bridge.CheckSerial(s.setup.Serial); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (s *settings) save() {
	d := s.d
	if !d.report(s.check()) || !d.report(d.lib.Put(s.setup)) {
		return
	}
	s.box.Hide()
	d.changed()
	if w := d.lisa; w != nil && w.m != nil && d.lib.IsOn(s.setup) && !d.lib.On().Setup.SameMachine(s.setup) {
		// The rest waits for it, unless it is told to
		w.askToRestart()
	}
}

// changeModel gives a Lisa another model. A name that only says the model goes on
// saying it.
func (d *desk) changeModel(setup library.Setup, model string) library.Setup {
	own := regexp.MustCompile("^" + regexp.QuoteMeta(library.ModelName(setup.Model)) + `( \d+)?$`)
	if model != setup.Model && own.MatchString(setup.Name) {
		setup.Name = d.lib.FreeName(library.ModelName(model))
	}
	setup.Model = model
	return setup
}

// refresh shows the settings as they are being changed
func (s *settings) refresh() {
	d, setup := s.d, &s.setup

	name := newLine(setup.Name)
	name.OnChanged = func(text string) { setup.Name = text }
	model := container.NewHBox(widget.NewLabel(library.ModelName(setup.Model)), newButton("Change…", func() {
		d.chooseModel(setup.Model, func(model string) {
			change := func() { s.setup = d.changeModel(s.setup, model); s.refresh() }
			// The loader of the Lisa OS looks for its blocks in other places on
			// each kind of disk, and stops at the error 75
			if (model == izlisa.Model25) == (setup.Model == izlisa.Model25) || len(setup.HardDisks) == 0 {
				change()
				return
			}
			d.confirm("Change the model?", "The hard disk of a Lisa 2/5 is a ProFile, and that of the others a Widget. "+
				"A system installed on one does not start from the other: the Lisa stops at the error 75, as a real one does. "+
				"Changing back leaves it as it was.", "Change it", change)
		})
	}))
	var memories []string
	for _, kb := range library.Memories {
		memories = append(memories, memoryOf(kb))
	}
	memory := choice(memories, slices.Index(library.Memories, setup.RamKb), func(i int) { setup.RamKb = library.Memories[i] })
	var names []string
	current := 0
	for i, k := range keyboards {
		names = append(names, k.name)
		if k.option == setup.Keyboard {
			current = i
		}
	}
	keys := choice(names, current, func(i int) { setup.Keyboard = keyboards[i].option })

	speed := widget.NewCheck("Full speed: as fast as the computer can", nil)
	speed.SetChecked(setup.FullSpeed)
	speed.OnChanged = func(is bool) { setup.FullSpeed = is }
	printer := widget.NewCheck("An ImageWriter on the serial port B, for Preferences to be told of", nil)
	printer.SetChecked(setup.Printer)
	printer.OnChanged = func(is bool) { setup.Printer = is }

	serial := newLine(setup.Serial)
	serial.SetPlaceHolder("12345678, the one of izlisa")
	serial.OnChanged = func(text string) { setup.Serial = text }
	serialLine := container.NewBorder(nil, small("The tools installed on a Lisa open only on its number, eight digits."), nil, nil, serial)

	var all []fyne.CanvasObject
	if d.lib.IsOn(*setup) || d.lib.IsElsewhere(*setup) {
		all = append(all, small("The Lisa is on. Its name and its speed change at once, and the rest the next time it starts."))
	}
	s.content.Objects = append(all,
		widget.NewCard("", "Lisa", widget.NewForm(
			widget.NewFormItem("Name", name), widget.NewFormItem("Model", model),
			widget.NewFormItem("Memory", memory), widget.NewFormItem("Keyboard", keys))),
		widget.NewCard("", "Disks", s.disks()),
		widget.NewCard("", "How it runs", container.NewVBox(speed, printer,
			widget.NewForm(widget.NewFormItem("Serial number", serialLine), widget.NewFormItem("Boot ROM", s.rom())))),
	)
	s.content.Refresh()
}

// choice is one of a few, told by its place
func choice(options []string, current int, chosen func(int)) *widget.Select {
	is := widget.NewSelect(options, nil)
	is.SetSelectedIndex(current)
	is.OnChanged = func(string) { chosen(is.SelectedIndex()) }
	return is
}

func (s *settings) rom() fyne.CanvasObject {
	d, model := s.d, s.setup.Model
	name := "H, of the Lisa 2"
	if s.setup.IsMac() {
		name = "3A, of the Macintosh XL"
	}
	state := ", here and ready"
	forget := newButton("Download it again next time", func() {
		d.report(bridge.ForgetROM(model))
		s.refresh()
	})
	if !bridge.HasROM(model) {
		state = ", downloaded the first time it starts"
		forget.Disable()
	}
	return container.NewVBox(widget.NewLabel(name+state), container.NewHBox(
		newButton("Take it from a file…", func() {
			d.pickFiles("Boot ROM", d.window, nil, func(file string) {
				d.report(bridge.ImportROM(file, model))
				s.refresh()
			})
		}), forget))
}

func (s *settings) disks() fyne.CanvasObject {
	d, setup := s.d, &s.setup
	list := container.NewVBox()
	row := func(icon fyne.Resource, title, file, none string, p place, more ...*fyne.MenuItem) {
		text, buttons := none, container.NewHBox()
		if file != "" {
			text = file
			disk, err := d.lib.Disk(file)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				text = "Missing: " + file
				buttons.Add(newButton("Find it…", func() {
					d.findDisk(file, *setup, s.once(func(found library.Disk) { *setup = setup.Replaced(file, found.File) }))
				}))
			case err != nil:
				text = "Damaged, or not a disk of the Lisa: " + file
			case !disk.Fits(*setup):
				text = "For the Macintosh XL: " + file
			}
			title += ": " + library.NameOf(file)
		}
		label := "Change"
		if file == "" {
			label = "Choose"
		}
		var choose *button
		choose = newIconButton(label, theme.MenuDropDownIcon(), func() { showMenu(choose, append(d.ways(p), more...)...) })
		choose.IconPlacement = widget.ButtonIconTrailingText
		buttons.Add(choose)
		name := widget.NewLabel(title)
		name.Truncation = fyne.TextTruncateEllipsis
		list.Add(container.NewBorder(nil, nil, widget.NewIcon(icon), container.NewCenter(buttons), container.NewVBox(name, small(text))))
	}
	in := func(diskettes bool, put func(string)) place {
		return place{diskettes: diskettes, setup: *setup, elsewhere: s.putElsewhere,
			chosen: s.once(func(disk library.Disk) { put(disk.File) })}
	}
	action := func(label string, do func()) *fyne.MenuItem {
		return fyne.NewMenuItem(label, func() { do(); s.refresh() })
	}

	var out []*fyne.MenuItem
	if setup.Diskette != "" {
		// The next one takes its place
		out = append(out, fyne.NewMenuItemSeparator(), action("Take it out", func() { setup.Diskette, setup.NextDiskette = setup.NextDiskette, "" }))
	}
	row(theme.DocumentSaveIcon(), "Diskette drive", setup.Diskette, "Empty",
		in(true, func(file string) { setup.Diskette = file }), out...)
	if setup.Diskette != "" {
		out = nil
		if setup.NextDiskette != "" {
			out = append(out, fyne.NewMenuItemSeparator(), action("Take it out", func() { setup.NextDiskette = "" }))
		}
		row(theme.DocumentSaveIcon(), "Next diskette", setup.NextDiskette, "None. It goes in when the first one is ejected",
			in(true, func(file string) { setup.NextDiskette = file }), out...)
	}

	setHard := func(i int, file string) {
		setup.HardDisks = slices.Clone(setup.HardDisks)
		setup.HardDisks[i] = file
	}
	for i, file := range setup.HardDisks {
		title := fmt.Sprintf("ProFile, on the card in slot %v", (i+1)/2)
		more := []*fyne.MenuItem{fyne.NewMenuItemSeparator()}
		if i == 0 {
			title = "ProFile"
			if setup.Model != izlisa.Model25 {
				title = "Widget, inside"
			}
		} else {
			more = append(more, action("Make it the first", func() {
				setup.HardDisks = slices.Insert(slices.Delete(slices.Clone(setup.HardDisks), i, i+1), 0, file)
			}))
		}
		more = append(more, action("Disconnect", func() {
			setup.HardDisks = slices.Delete(slices.Clone(setup.HardDisks), i, i+1)
		}))
		row(theme.StorageIcon(), title, file, "", in(false, func(file string) { setHard(i, file) }), more...)
	}
	if len(setup.HardDisks) < library.MaxHardDisks {
		title := "Another hard disk"
		if len(setup.HardDisks) == 0 {
			title = "Hard disk"
		}
		row(theme.StorageIcon(), title, "", "None", in(false, func(file string) {
			setup.HardDisks = append(slices.Clone(setup.HardDisks), file)
		}))
	}
	how := "The Lisa writes on these files. It starts from the first hard disk, or from the diskette if there is none. For another one, press Alt-3, which is Apple-3, as it starts, once it beeps, and choose it."
	if setup.IsMac() {
		how = "It writes on these files. It starts from MacWorks, on a diskette or installed on its hard disk."
	}
	list.Add(small(how))
	return list
}

// once puts a disk in the settings unless it is in them already
func (s *settings) once(put func(library.Disk)) func(library.Disk) {
	return func(disk library.Disk) {
		if s.setup.Has(disk.File) {
			s.d.report(errors.New("“" + disk.Name() + "” is in this Lisa already"))
			return
		}
		put(disk)
		s.refresh()
	}
}

// putElsewhere puts what was downloaded from the list of another place in its own
func (s *settings) putElsewhere(disks []library.Disk) {
	first := disks[0]
	switch {
	case !first.Fits(s.setup):
		s.d.report(errors.New("“" + first.Name() + "” is for the Macintosh XL"))
	case first.IsDiskette && s.setup.Diskette == "":
		s.once(func(disk library.Disk) { s.setup.Diskette = disk.File })(first)
	case !first.IsDiskette && len(s.setup.HardDisks) < library.MaxHardDisks:
		s.once(func(disk library.Disk) { s.setup.HardDisks = append(slices.Clone(s.setup.HardDisks), disk.File) })(first)
	default:
		s.d.tellSaved("There is no place free for it here", first.File)
	}
}

// showParameterMemory shows what a Lisa remembers when it is off, and resets it
func (d *desk) showParameterMemory(setup library.Setup) {
	var memory struct {
		State             string
		Settings, Devices []izlisa.PramSetting
	}
	file := d.lib.PramFile(setup)
	data, err := bridge.ParameterMemory(file)
	if err != nil {
		// Cut short, or anything else that the Lisa would forget as it starts
		memory.State = "ignored"
	} else if !d.report(json.Unmarshal([]byte(data), &memory)) {
		return
	}
	on := d.lib.IsOn(setup) || d.lib.IsElsewhere(setup)
	about := "This is what it remembers, and what it starts with."
	switch {
	case on && memory.State != "valid":
		about = "It has not been kept yet: it is when the Lisa is turned off."
	case memory.State == "blank":
		about = "It is blank, as with a flat battery. The Lisa starts from its first hard disk, or from the diskette if there is none."
	case memory.State == "ignored":
		about = "What there is in it is damaged or of another system, and the Office System ignores it."
	case on:
		about = "This is what it had the last time it was kept. It is changed in Preferences, on the Lisa."
	}
	list := container.NewVBox(wrapped(about))
	table := func(title string, settings []izlisa.PramSetting) {
		if len(settings) == 0 {
			return
		}
		form := widget.NewForm()
		for _, setting := range settings {
			form.Append(setting.Name, wrapped(setting.Value))
		}
		list.Add(heading(title))
		list.Add(form)
	}
	table("What it says", memory.Settings)
	table("Devices configured", memory.Devices)

	var box *box
	reset := danger("Reset…", func() {
		d.confirm("Reset the parameter memory of "+short(setup.Name)+"?",
			"It starts from its first hard disk the next time. The Office System then puts back the copy of the Preferences that it keeps on its startup disk: "+
				"what is wrong in that copy is to be changed in Preferences.", "Reset", func() {
				box.Hide()
				d.report(os.Remove(file))
			})
	})
	if on || memory.State == "blank" {
		reset.Disable()
	}
	if on {
		how := "To reset it, turn off the Lisa first."
		list.Objects = append([]fyne.CanvasObject{list.Objects[0], small(how)}, list.Objects[1:]...)
	}
	box = newBox("Parameter memory of "+short(setup.Name), container.NewVScroll(list), d.window)
	box.answers(reset, primary("Close", func() { box.Hide() }))
	box.Resize(fyne.NewSize(560, 520))
	box.Show()
}
