package main

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"golang.org/x/image/draw"

	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
)

// The printed pages

/*
pagesWindow is the window with what was printed, apart from the one of the Lisa,
which can go on meanwhile.
*/
type pagesWindow struct {
	d      *desk
	window fyne.Window
	pages  *fyne.Container

	// ticked are all the pages, with the ones to do something with
	ticked       map[string]bool
	tickedByHand bool
	shown        string
}

func (d *desk) showPages() {
	if d.pages != nil {
		d.pages.window.RequestFocus()
		return
	}
	h := &pagesWindow{d: d, window: d.app.NewWindow("Printed pages"), pages: container.NewStack(), ticked: map[string]bool{}}
	d.pages = h
	h.window.SetContent(h.pages)
	h.window.SetOnClosed(func() { d.pages = nil })
	h.window.SetMainMenu(fyne.NewMainMenu(
		fyne.NewMenu("File", item("Close the window", key(fyne.KeyW, fyne.KeyModifierShortcutDefault), h.window.Close)),
		d.helpMenu(func() fyne.Window { return h.window })))
	h.window.Resize(fyne.NewSize(760, 560))
	h.refresh()
	h.window.Show()
}

func (h *pagesWindow) refresh() {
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
				if !d.reportOn(err, h.window) {
					return
				}
				d.temporary = folder
			}
			file := filepath.Join(d.temporary, name())
			if d.reportOn(library.SavePDF(pages, file), h.window) {
				d.openFile(file)
			}
		})),
		newIconButton("Save as PDF…", theme.DocumentSaveIcon(), ticked(func(pages []string) {
			d.pickSave("Save as PDF", name(), h.window, func(file string) {
				if d.reportOn(library.SavePDF(pages, file), h.window) {
					// It is for anybody the user gives it to
					os.Chmod(file, 0o644)
				}
			})
		})),
		newIconButton("Delete…", theme.DeleteIcon(), ticked(func(pages []string) {
			d.confirmOn(h.window, "Delete "+count(len(pages), "page", "pages")+"?", "They can not be had back.", "Delete", func() {
				for _, page := range pages {
					d.reportOn(os.Remove(page), h.window)
				}
				h.refresh()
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
