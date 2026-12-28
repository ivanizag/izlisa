package main

import (
	_ "embed"
	"encoding/json"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ivanizag/izlisa/frontend/shared/version"
)

//go:generate go run github.com/ivanizag/izlisa/frontend/shared/licences -o licences.json -on linux/amd64,windows/amd64,darwin/arm64,darwin/amd64 .

//go:embed licences.json
var licences []byte

//go:embed icon.svg
var iconData []byte

var appIcon = fyne.NewStaticResource("icon.svg", iconData)

func (d *desk) helpMenu(window func() fyne.Window) *fyne.Menu {
	return fyne.NewMenu("Help",
		fyne.NewMenuItem("Things to do with a Lisa", func() { d.browse(activities + "README.md") }),
		fyne.NewMenuItem("Manual", func() { d.browse(manual) }),
		fyne.NewMenuItem("izlisa on GitHub", func() { d.browse(repository) }),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Keys", unlessAsking(window, func() { showKeys(window()) })),
		fyne.NewMenuItem("Licences", unlessAsking(window, func() { d.showLicences(window()) })),
		fyne.NewMenuItem(aboutLabel, unlessAsking(window, func() { d.showAbout(window()) })),
	)
}

// aboutLabel is also how the menu of the application of a Mac finds it
const aboutLabel = "About izlisa"

func (d *desk) showAbout(window fyne.Window) {
	icon := canvas.NewImageFromResource(appIcon)
	icon.FillMode = canvas.ImageFillContain
	icon.SetMinSize(fyne.NewSquareSize(96))

	name := widget.NewLabelWithStyle("izlisa", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	name.SizeName = theme.SizeNameHeadingText
	// To be copied when telling of a problem
	build := widget.NewLabel("Version " + version.String() + "\n" + runtime.GOOS + "/" + runtime.GOARCH + ", " + runtime.Version())
	build.Selectable = true

	link := func(text, page string) fyne.CanvasObject {
		h := widget.NewHyperlink(text, nil)
		h.OnTapped = func() { d.browse(page) }
		return h
	}
	content := container.NewVBox(
		container.NewBorder(nil, nil, container.NewPadded(icon), nil, container.NewVBox(name, build)),
		wrapped("An emulator of the Apple Lisa 2/5 and 2/10 and of the Macintosh XL. It runs their own boot ROM, "+
			"the Lisa Office System, the Workshop, MacWorks and the rest of their software."),
		wrapped("© 2026 Iván Izaguirre. It is free software, under the MIT licence. "+
			"It is not affiliated with Apple, the maker of the Lisa and the Macintosh."),
		link("github.com/ivanizag/izlisa", repository),
		container.NewHBox(link("Releases", repository+"/releases"), link("Report a problem", repository+"/issues"),
			link("Manual", manual)),
	)

	box := newBox("About izlisa", content, window)
	box.answers(
		newButton("Licences", func() { box.Hide(); d.showLicences(window) }),
		primary("Close", box.Hide),
	)
	box.Resize(fyne.NewSize(520, 400))
	box.Show()
}

func showKeys(window fyne.Window) {
	form := widget.NewForm()
	for _, key := range [][2]string{
		{"Alt or Super", "Apple, on the Lisa"},
		{"Control", "Option, on the Lisa"},
		{"Caps Lock", "Alpha Lock, which locks as on the Lisa"},
		{"F1", "Turn off"},
		{"F2", "Insert a diskette"},
		{"F4", "Settings"},
		{"F5", "Full speed, and back. The Lisa does not beep then"},
		{"F8", "Type the text of the clipboard of the computer. Again, or Esc, stops it"},
		{"Shift F8", "Copy from the Clipboard of the Lisa. After Copy on the Lisa, click on its desktop first"},
		{"F9", "The keyboard of the Lisa"},
		{fullScreenKeyName, "Full screen. Esc leaves it"},
		{"F12", "Save a screenshot"},
		{"Pause", "Stop the Lisa, and go on"},
		{"Right click", "Give the mouse back, with Capture the mouse in the Lisa menu"},
	} {
		form.Append(key[0], wrapped(key[1]))
	}
	box := newNote("Keys, with a Lisa on", "Close", container.NewVScroll(form), window)
	box.Resize(fyne.NewSize(560, 560))
	box.Show()
}

func (d *desk) showLicences(window fyne.Window) {
	var all []struct{ Name, Source, Text string }
	if err := json.Unmarshal(licences, &all); err != nil {
		d.showError(err, window)
		return
	}
	text := widget.NewLabel("izlisa is made with these, and thanks their authors.")
	text.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(text)
	list := widget.NewList(func() int { return len(all) }, func() fyne.CanvasObject { return cell() },
		func(i widget.ListItemID, o fyne.CanvasObject) { o.(*widget.Label).SetText(all[i].Name) })
	list.OnSelected = func(i widget.ListItemID) {
		text.SetText(all[i].Source + "\n\n" + all[i].Text)
		scroll.ScrollToTop()
	}
	split := container.NewHSplit(list, scroll)
	split.SetOffset(0.4)
	box := newNote("Licences", "Close", split, window)
	box.Resize(fyne.NewSize(760, 540))
	box.Show()
}
