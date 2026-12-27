package main

import (
	_ "embed"
	"encoding/json"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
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
		fyne.NewMenuItem("About izlisa", unlessAsking(window, func() {
			tell("izlisa", "izlisa "+version+" is an emulator of the Apple Lisa 2 and the Macintosh XL, that runs their real boot ROM and software.\n\n"+
				"It is free, with its source under the MIT licence.", window())
		})),
	)
}

func showKeys(window fyne.Window) {
	form := widget.NewForm()
	for _, key := range [][2]string{
		{"Alt or Super", "Apple, on the Lisa"},
		{"Control", "Option, on the Lisa"},
		{"Caps Lock", "Alpha Lock, which locks as on the Lisa"},
		{"F1", "Turn off"},
		{"F2", "Insert a diskette"},
		{"F3", "All the Lisas and disks"},
		{"F4", "Settings"},
		{"F5", "Full speed, and back. The Lisa does not beep then"},
		{"F8", "Type the text of the clipboard of the computer. Again, or Esc, stops it"},
		{"Shift F8", "Copy from the Clipboard of the Lisa. After Copy on the Lisa, click on its desktop first"},
		{"F9", "The keyboard of the Lisa"},
		{"F11", "Full screen, and back"},
		{"F12", "Save a screenshot"},
		{"Pause", "Stop the Lisa, and go on"},
	} {
		form.Append(key[0], wrapped(key[1]))
	}
	box := newNote("Keys, in the window of a Lisa", "Close", container.NewVScroll(form), window)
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
