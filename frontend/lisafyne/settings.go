package main

import (
	"encoding/json"
	"errors"
	"fmt"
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

// settingsWindow are the settings of a Lisa. They are kept as they are changed,
// and used the next time it starts.
type settingsWindow struct {
	d       *desk
	id      string
	window  fyne.Window
	content *fyne.Container
	scroll  *container.Scroll
	shown   string

	// name and serial are where they are typed, and typed what is in them that
	// is not kept yet
	name, serial *line
	setup        library.Setup
}

var keyboards = []struct{ option, name string }{
	{"us", "United States"}, {"uk", "United Kingdom"}, {"ca-fr", "Canada, in French"}, {"dk", "Danish"},
	{"nl", "Dutch"}, {"fr", "French"}, {"de", "German"}, {"it", "Italian"}, {"es", "Spanish"},
	{"se", "Swedish"}, {"ch-fr", "Swiss, in French"}, {"ch-de", "Swiss, in German"},
}

func newSettingsWindow(d *desk, setup library.Setup) *settingsWindow {
	s := &settingsWindow{d: d, id: setup.ID, window: d.app.NewWindow("")}
	s.content = container.NewVBox()
	s.scroll = container.NewVScroll(container.NewPadded(s.content))
	s.window.SetContent(s.scroll)
	s.window.SetOnClosed(func() { delete(d.settings, s.id) })
	s.window.SetCloseIntercept(s.close)
	control := func(name fyne.KeyName) fyne.Shortcut { return key(name, fyne.KeyModifierShortcutDefault) }
	quit := d.quitItem()
	quit.Shortcut = control(fyne.KeyQ)
	s.window.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu("File", item("Close the window", control(fyne.KeyW), s.close), quit),
		d.helpMenu(func() fyne.Window { return s.window })))
	s.window.Resize(fyne.NewSize(620, 760))
	s.refresh()
	return s
}

// change keeps the settings, with what is typed and nobody has kept
func (s *settingsWindow) change(setup library.Setup) {
	setup, _ = s.withTyped(setup)
	s.d.report(s.d.lib.Put(setup), s.window)
	s.d.changed()
}

// withTyped puts in some settings the name and the serial number as they are in
// the window. It fails with what can not be, which is left as it was.
func (s *settingsWindow) withTyped(setup library.Setup) (library.Setup, error) {
	var errs []error
	switch name := strings.TrimSpace(s.name.Text); {
	case name == s.setup.Name:
	case name == "":
		errs = append(errs, errors.New("a Lisa needs a name"))
	case s.d.lib.FreeName(name) != name:
		errs = append(errs, errors.New("there is another Lisa named "+name))
	default:
		setup.Name = name
	}
	if serial := strings.TrimSpace(s.serial.Text); serial != s.setup.Serial {
		if err := bridge.CheckSerial(serial); err != nil {
			errs = append(errs, err)
		} else {
			setup.Serial = serial
		}
	}
	return setup, errors.Join(errs...)
}

// keepTyped keeps what is typed, if there is something, and tells if it could
func (s *settingsWindow) keepTyped() bool {
	setup, there := s.d.lib.Setup(s.id)
	if !there {
		return true
	}
	typed, err := s.withTyped(setup)
	if typed.Name != setup.Name || typed.Serial != setup.Serial {
		s.change(typed)
	}
	return s.d.report(err, s.window)
}

// close keeps what is typed first. A name or a serial number that can not be is
// told of once, and goes.
func (s *settingsWindow) close() {
	if s.keepTyped() {
		s.window.Close()
	} else {
		s.name.SetText(s.setup.Name)
		s.serial.SetText(s.setup.Serial)
	}
}

// open goes to the Lisa, with what is typed
func (s *settingsWindow) open() {
	if !s.keepTyped() {
		return
	}
	if setup, there := s.d.lib.Setup(s.id); there {
		s.d.open(setup, s.window)
	}
}

// changeModel gives a Lisa another model. A name that only says the model goes on
// saying it.
func (s *settingsWindow) changeModel(setup library.Setup, model string) library.Setup {
	own := regexp.MustCompile("^" + regexp.QuoteMeta(library.ModelName(setup.Model)) + `( \d+)?$`)
	if model != setup.Model && own.MatchString(setup.Name) {
		setup.Name = s.d.lib.FreeName(library.ModelName(model))
	}
	setup.Model = model
	return setup
}

func (s *settingsWindow) refresh() {
	d := s.d
	setup, there := d.lib.Setup(s.id)
	if !there {
		s.window.Close()
		return
	}
	on, asleep := d.lib.On(s.id), d.lib.IsAsleep(setup)
	waits := on != nil && on.Machine != nil && !on.Setup.SameMachine(setup)
	// It is made again only if there is something new in it: what is being typed
	// would be lost
	state := fmt.Sprintf("%+v %v %v %v %v", setup, on != nil, waits, asleep, bridge.HasROM(setup.Model))
	for _, disk := range d.lib.Disks() {
		state += disk.ID()
	}
	if state == s.shown {
		return
	}
	s.shown = state
	// What is half typed stays when it is made again
	typedName, typedSerial := setup.Name, setup.Serial
	if s.name != nil {
		if s.name.Text != s.setup.Name {
			typedName = s.name.Text
		}
		if s.serial.Text != s.setup.Serial {
			typedSerial = s.serial.Text
		}
	}
	s.setup = setup
	s.window.SetTitle("Settings of " + setup.Name)

	inLine := func(objects ...fyne.CanvasObject) fyne.CanvasObject { return container.NewHBox(objects...) }
	var top fyne.CanvasObject
	switch {
	case waits:
		top = container.NewBorder(nil, nil, nil, primary("Restart it…", func() {
			if w := d.lisas[s.id]; w != nil && s.keepTyped() {
				w.window.RequestFocus()
				w.askToRestart()
			}
		}), small("What you have changed is used the next time it starts."))
	case on != nil:
		top = container.NewBorder(nil, nil, nil, primary("Go to it", s.open), small("It is on."))
	case asleep:
		top = container.NewBorder(nil, nil, nil, primary("Go on", s.open),
			small("It goes on from where you left it. With other disks, another model or any other change of the machine it starts afresh, as after pulling the plug."))
	default:
		top = container.NewBorder(nil, nil, nil, primary("Turn on", s.open), small("It is off."))
	}

	name := newLine(typedName)
	name.OnSubmitted = func(string) { s.keepTyped() }
	named := container.NewBorder(nil, nil, nil, newButton("Rename", func() { s.keepTyped() }), name)

	model := inLine(widget.NewLabel(library.ModelName(setup.Model)), newButton("Change…", func() {
		d.chooseModel("Model", setup.Model, nil, s.window, func(model string) {
			change := func() { s.change(s.changeModel(setup, model)) }
			// The loader of the Lisa OS looks for its blocks in other places on
			// each kind of disk, and stops at the error 75
			if (model == izlisa.Model25) == (setup.Model == izlisa.Model25) || len(setup.HardDisks) == 0 {
				change()
				return
			}
			d.confirm("Change the model?", "The hard disk of a Lisa 2/5 is a ProFile, and that of the others a Widget. "+
				"A system installed on one does not start from the other: the Lisa stops at the error 75, as a real one does. "+
				"Changing back leaves it as it was.", "Change it", s.window, change)
		})
	}))
	var memories []string
	for _, kb := range library.Memories {
		memories = append(memories, memoryOf(kb))
	}
	memory := choice(memories, slices.Index(library.Memories, setup.RamKb), func(i int) {
		setup.RamKb = library.Memories[i]
		s.change(setup)
	})
	var names []string
	current := 0
	for i, k := range keyboards {
		names = append(names, k.name)
		if k.option == setup.Keyboard {
			current = i
		}
	}
	keys := choice(names, current, func(i int) {
		setup.Keyboard = keyboards[i].option
		s.change(setup)
	})

	speed := widget.NewCheck("Full speed: as fast as the computer can", nil)
	speed.SetChecked(setup.FullSpeed)
	speed.OnChanged = func(is bool) { setup.FullSpeed = is; s.change(setup) }
	printer := widget.NewCheck("An ImageWriter on the serial port B, for Preferences to be told of", nil)
	printer.SetChecked(setup.Printer)
	printer.OnChanged = func(is bool) { setup.Printer = is; s.change(setup) }

	serial := newLine(typedSerial)
	serial.SetPlaceHolder("12345678, the one of izlisa")
	serial.OnSubmitted = func(string) { s.keepTyped() }
	s.name, s.serial = name, serial
	serialLine := container.NewBorder(nil, small("The tools installed on a Lisa open only on its number, eight digits."), nil,
		newButton("Use it", func() { s.keepTyped() }), serial)

	remove := danger("Delete…", func() { d.askToDeleteLisa(setup, s.window) })
	if on != nil {
		remove.Disable()
	}

	s.content.Objects = []fyne.CanvasObject{
		top,
		widget.NewCard("", "Lisa", widget.NewForm(
			widget.NewFormItem("Name", named), widget.NewFormItem("Model", model),
			widget.NewFormItem("Memory", memory), widget.NewFormItem("Keyboard", keys))),
		widget.NewCard("", "Disks", s.disks(setup)),
		widget.NewCard("", "How it runs", container.NewVBox(speed, printer,
			widget.NewForm(widget.NewFormItem("Serial number", serialLine), widget.NewFormItem("Boot ROM", s.rom(setup))))),
		widget.NewCard("", "This Lisa", inLine(
			newButton("Duplicate", func() {
				if !s.keepTyped() {
					return
				}
				setup, _ := d.lib.Setup(s.id)
				copied, err := d.lib.Duplicate(setup)
				if d.report(err, s.window) {
					d.changed()
					d.showSettings(copied.ID)
				}
			}),
			newButton("Parameter memory…", func() { d.showParameterMemory(setup, s.window) }), spacer(), remove)),
	}
	s.content.Refresh()
}

// choice is one of a few, told by its place
func choice(options []string, current int, chosen func(int)) *widget.Select {
	is := widget.NewSelect(options, nil)
	is.SetSelectedIndex(current)
	is.OnChanged = func(string) { chosen(is.SelectedIndex()) }
	return is
}

func (s *settingsWindow) rom(setup library.Setup) fyne.CanvasObject {
	d := s.d
	name := "H, of the Lisa 2"
	if setup.IsMac() {
		name = "3A, of the Macintosh XL"
	}
	state := ", here and ready"
	forget := newButton("Download it again next time", func() {
		d.report(bridge.ForgetROM(setup.Model), s.window)
		d.changed()
	})
	if !bridge.HasROM(setup.Model) {
		state = ", downloaded the first time it starts"
		forget.Disable()
	}
	return container.NewVBox(widget.NewLabel(name+state), container.NewHBox(
		newButton("Take it from a file…", func() {
			d.pickFiles("Boot ROM", s.window, false, nil, func(files []string) {
				d.report(bridge.ImportROM(files[0], setup.Model), s.window)
				d.changed()
			})
		}), forget))
}

func (s *settingsWindow) disks(setup library.Setup) fyne.CanvasObject {
	d := s.d
	list := container.NewVBox()
	row := func(icon fyne.Resource, title, text string, buttons ...fyne.CanvasObject) {
		list.Add(container.NewBorder(nil, nil, widget.NewIcon(icon), container.NewCenter(container.NewHBox(buttons...)),
			container.NewVBox(widget.NewLabel(title), small(text))))
	}
	describe := func(id, none string) string {
		disk, there := d.lib.Disk(id)
		switch {
		case id == "":
			return none
		case !there:
			return nameOf(id) + " is not here any more"
		case !disk.Fits(setup):
			return disk.Name() + ", which is for the Macintosh XL"
		}
		return disk.Name()
	}
	drive := func(id string, choose, empty func()) []fyne.CanvasObject {
		if id == "" {
			return []fyne.CanvasObject{newButton("Choose…", choose)}
		}
		return []fyne.CanvasObject{newButton("Change…", choose), newButton("Take out", empty)}
	}
	inUse := func(id string) string {
		switch id {
		case setup.Diskette:
			return "in the drive"
		case setup.NextDiskette:
			return "the next one"
		}
		return ""
	}

	row(theme.DocumentSaveIcon(), "Diskette drive", describe(setup.Diskette, "Empty"), drive(setup.Diskette, func() {
		s.choose(setup, "Diskette drive", true, func(disk library.Disk) string { return inUse(disk.ID()) }, func(disk library.Disk) {
			setup.Diskette = disk.ID()
			s.change(setup)
		}, s.putElsewhere)
	}, func() {
		// The next one takes its place
		setup.Diskette, setup.NextDiskette = setup.NextDiskette, ""
		s.change(setup)
	})...)
	if setup.Diskette != "" {
		row(theme.DocumentSaveIcon(), "Next diskette", describe(setup.NextDiskette, "None. It goes in when the first one is ejected"),
			drive(setup.NextDiskette, func() {
				s.choose(setup, "Next diskette", true, func(disk library.Disk) string { return inUse(disk.ID()) }, func(disk library.Disk) {
					setup.NextDiskette = disk.ID()
					s.change(setup)
				}, nil)
			}, func() {
				setup.NextDiskette = ""
				s.change(setup)
			})...)
	}

	for i, id := range setup.HardDisks {
		place := fmt.Sprintf("ProFile, on the card in slot %v", (i+1)/2)
		if i == 0 {
			place = "ProFile"
			if setup.Model != izlisa.Model25 {
				place = "Widget, the hard disk inside"
			}
		}
		buttons := []fyne.CanvasObject{}
		if i > 0 {
			buttons = append(buttons, newButton("Make it the first", func() {
				setup.HardDisks = append([]string{id}, without(setup.HardDisks, id)...)
				s.change(setup)
			}))
		}
		buttons = append(buttons, newButton("Disconnect", func() {
			setup.HardDisks = without(setup.HardDisks, id)
			s.change(setup)
		}))
		row(theme.StorageIcon(), place, describe(id, ""), buttons...)
	}
	add := newIconButton("Add a hard disk…", theme.ContentAddIcon(), func() {
		s.choose(setup, "Add a hard disk", false, func(disk library.Disk) string {
			if slices.Contains(setup.HardDisks, disk.ID()) {
				return "connected already"
			}
			return ""
		}, func(disk library.Disk) {
			setup.HardDisks = append(slices.Clone(setup.HardDisks), disk.ID())
			s.change(setup)
		}, s.putElsewhere)
	})
	if len(setup.HardDisks) >= library.MaxHardDisks {
		add.Disable()
	}
	list.Add(container.NewHBox(add))
	how := "It starts from the first hard disk, or from the diskette if there is none. For another one, press Alt-3, which is Apple-3, as it starts, once it beeps, and choose it."
	if setup.IsMac() {
		how = "It starts from MacWorks, on a diskette or installed on its hard disk."
	}
	list.Add(small(how))
	return list
}

func without(disks []string, disk string) []string {
	return slices.DeleteFunc(slices.Clone(disks), func(other string) bool { return other == disk })
}

func (s *settingsWindow) choose(setup library.Setup, title string, diskettes bool, whyNot func(library.Disk) string,
	chosen func(library.Disk), elsewhere func([]library.Disk)) {
	s.d.chooseDisk(chooser{
		title: title, diskettes: diskettes, setup: setup, window: s.window,
		whyNot: whyNot, chosen: chosen, elsewhere: elsewhere,
	})
}

// putElsewhere puts what was downloaded from the list of another place in its own
func (s *settingsWindow) putElsewhere(disks []library.Disk) {
	setup, there := s.d.lib.Setup(s.id)
	if !there {
		return
	}
	first := disks[0]
	switch {
	case first.IsDiskette && setup.Diskette == "":
		setup.Diskette = first.ID()
	case !first.IsDiskette && len(setup.HardDisks) < library.MaxHardDisks:
		setup.HardDisks = append(slices.Clone(setup.HardDisks), first.ID())
	default:
		tell("Added to your disks", "There is no place free for it here.", s.window)
		return
	}
	s.change(setup)
}

// showParameterMemory shows what a Lisa remembers when it is off, and resets it
func (d *desk) showParameterMemory(setup library.Setup, window fyne.Window) {
	var memory struct {
		State             string
		Settings, Devices []izlisa.PramSetting
	}
	file := d.lib.PramFile(setup)
	data, err := bridge.ParameterMemory(file)
	if err != nil {
		// Cut short, or anything else that the Lisa would forget as it starts
		memory.State = "ignored"
	} else if !d.report(json.Unmarshal([]byte(data), &memory), window) {
		return
	}
	on, asleep := d.lib.On(setup.ID) != nil, d.lib.IsAsleep(setup)
	about := "This is what it remembers, and what it starts with."
	switch {
	case on && memory.State != "valid":
		about = "It has not been kept yet: it is when the Lisa is left or turned off."
	case memory.State == "blank":
		about = "It is blank, as with a flat battery. The Lisa starts from its first hard disk, or from the diskette if there is none."
	case memory.State == "ignored":
		about = "What there is in it is damaged or of another system, and the Office System ignores it."
	case on || asleep:
		about = "This is what it had the last time it was left or turned off. It is changed in Preferences, on the Lisa."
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
				"what is wrong in that copy is to be changed in Preferences.", "Reset", window, func() {
				box.Hide()
				d.report(os.Remove(file), window)
			})
	})
	if on || asleep || memory.State == "blank" {
		reset.Disable()
	}
	if on || asleep {
		how := "To reset it, turn off the Lisa first."
		if asleep {
			how = "To reset it, go on with the Lisa and turn it off first, or pull its plug."
		}
		list.Objects = append([]fyne.CanvasObject{list.Objects[0], small(how)}, list.Objects[1:]...)
	}
	box = newBox("Parameter memory of "+short(setup.Name), container.NewVScroll(list), window)
	box.answers(reset, primary("Close", func() { box.Hide() }))
	box.Resize(fyne.NewSize(560, 520))
	box.Show()
}
