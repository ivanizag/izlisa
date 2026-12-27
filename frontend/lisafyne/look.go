package main

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// lookInside asks for a disk image and shows what is on it, as lisainfo does
func (d *desk) lookInside() {
	d.pickFiles("Look inside a disk", d.window, diskPatterns, func(file string) {
		d.useFile(file, d.showInside)
	})
}

func (d *desk) showInside(disk library.Disk) {
	if d.lib.Uses(disk.File) {
		// What the Lisa has done lately may be still to be written
		d.report(d.lib.On().Flush())
	}
	about := "A hard disk of "
	if disk.IsDiskette {
		about = "A diskette of "
	}
	about += disk.Size()
	if disk.IsMac {
		about += ", for the Macintosh XL"
	}
	box := newBox(short(disk.Name()), container.NewBorder(wrapped(about+", in "+filepath.Dir(disk.File)+"."), nil, nil, nil,
		contentsView(disk.File)), d.window)
	buttons := []*button{}
	if s, known := softwareOf(disk); known {
		buttons = append(buttons, newButton("What to do with it", func() { d.browse(activities + s.Activity + ".md") }))
	}
	if d.lisa == nil {
		buttons = append(buttons, newButton("New Lisa with it…", func() { box.Hide(); d.newLisaWith(disk) }))
	}
	box.answers(append(buttons, primary("Close", func() { box.Hide() }))...)
	box.Resize(fyne.NewSize(760, 560))
	box.Show()
}

type diskContents struct {
	Name         string
	Icons        []izlisa.DiskIcon
	Files        []izlisa.DiskFile
	Free, Blocks int
}

// contentsView is what is on a disk, as lisainfo lists it
func contentsView(file string) fyne.CanvasObject {
	c := &diskContents{}
	if data, err := bridge.DiskContents(file); err != nil || json.Unmarshal([]byte(data), c) != nil {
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
	headers(files, "Name", "Size", "Belongs to", "Modified")
	for i, width := range []float32{200, 170, 165} {
		icons.SetColumnWidth(i, width)
	}
	for i, width := range []float32{140, 100, 140, 165} {
		files.SetColumnWidth(i, width)
	}
	system := container.NewBorder(nil, nil, nil, nil, files)
	tabs := container.NewAppTabs()
	if len(c.Icons) > 0 {
		tabs.Append(container.NewTabItem(fmt.Sprintf("On the Desktop (%v)", len(c.Icons)), container.NewBorder(
			small("What the Lisa shows when you open this disk."), nil, nil, nil, icons)))
		system = container.NewBorder(
			small("How the Lisa stores it. Each file belongs to something on the Desktop, or to the system."),
			nil, nil, nil, files)
	} else {
		about = append(about, "It has nothing on the Desktop: the Office System has not used this disk.")
	}
	tabs.Append(container.NewTabItem(fmt.Sprintf("System files (%v)", len(c.Files)), system))
	return container.NewBorder(small(strings.Join(about, " ")), nil, nil, nil, tabs)
}

func cell() fyne.CanvasObject {
	label := widget.NewLabel("")
	label.Truncation = fyne.TextTruncateEllipsis
	return label
}
