package main

import (
	"embed"
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/ivanizag/izlisa/frontend/lisafyne/library"
)

//go:embed icons/*.svg
var icons embed.FS

func icon(name string) fyne.Resource {
	data, err := icons.ReadFile("icons/" + name + ".svg")
	if err != nil {
		panic(err)
	}
	return theme.NewThemedResource(fyne.NewStaticResource(name+".svg", data))
}

/*
toolbar is over the screen of a Lisa: what is done most, the drive and the hard
disks with their lights, and what there is to say, which is also what a button
does while the mouse is on it.
*/
type toolbar struct {
	object             fyne.CanvasObject
	tools              []*tool
	floppy, fullFloppy *canvas.Circle
	hardDisks          []hardDiskLamp
	fullNote           *canvas.Text
	fullBack           *canvas.Rectangle
	diskette, text     *widget.Label
	// about is what the button under the mouse does
	about, state, note string
	noteUntil          time.Time
	overScreen         string
}

// hardDiskLamp is the light of a hard disk, on the bar and in full screen
type hardDiskLamp struct {
	file       string
	circle     *canvas.Circle
	fullCircle *canvas.Circle
}

// The colours of the lights of the disks, that of the diskette and that of the
// hard disks
var (
	floppyLight   = color.NRGBA{0x30, 0xD0, 0x40, 0xFF}
	hardDiskLight = color.NRGBA{0xF0, 0x30, 0x30, 0xFF}
	noLight       = color.NRGBA{0x80, 0x80, 0x80, 0x60}
)

// fullSpeedState is told on the bar, and not over the screen all the time
const fullSpeedState = "Full speed"

// noteTime is how long something said in passing stays
const noteTime = 6 * time.Second

func newToolbar(w *lisaView) *toolbar {
	b := &toolbar{
		floppy: canvas.NewCircle(noLight), fullFloppy: canvas.NewCircle(color.Transparent),
		fullNote: canvas.NewText("", color.White), fullBack: canvas.NewRectangle(color.Transparent),
		diskette: widget.NewLabel(""), text: widget.NewLabel(""),
	}
	b.diskette.Truncation = fyne.TextTruncateEllipsis
	b.text.Truncation = fyne.TextTruncateEllipsis
	b.text.Alignment = fyne.TextAlignTrailing

	at := func() fyne.Window { return w.window }
	hint := func(text string) { b.about = text; b.tell() }
	add := func(icon fyne.Resource, about string, action func(), isOn func() bool) *tool {
		t := newTool(icon, about, action, isOn)
		t.onAbout = hint
		b.tools = append(b.tools, t)
		return t
	}
	// A light for each, which tells how many there are
	hardDisks := "No hard disk: add one in the settings (F4)"
	if n := len(w.setup.HardDisks); n > 0 {
		hardDisks = count(n, "hard disk", "hard disks") + ": change them in the settings (F4)"
	}
	lamps := container.New(layout.NewCustomPaddedHBoxLayout(0))
	for _, file := range w.setup.HardDisks {
		lamp := hardDiskLamp{file, canvas.NewCircle(noLight), canvas.NewCircle(color.Transparent)}
		b.hardDisks = append(b.hardDisks, lamp)
		lamps.Add(newHint(light(lamp.circle), library.NameOf(file), hint))
	}
	copies := add(theme.ContentCopyIcon(), "Copy from the Lisa's Clipboard (Shift F8)", w.copy, nil)
	copies.disabled = w.setup.IsMac()
	left := container.NewHBox(
		add(icon("diskette"), "Insert a diskette (F2)", unlessAsking(at, w.insert), nil), light(b.floppy),
		container.NewGridWrap(fyne.NewSize(150, b.diskette.MinSize().Height), b.diskette),
		add(icon("hard_disk"), hardDisks, unlessAsking(at, w.showSettings), nil), lamps,
		gap(),
		add(theme.ContentPasteIcon(), "Paste as typing (F8)", w.paste, func() bool { return w.m != nil && w.m.PasteLeft() > 0 }),
		copies,
		add(theme.MediaPhotoIcon(), "Save a screenshot (F12)", w.saveScreenshot, nil),
		gap(),
		add(theme.MediaPauseIcon(), "Pause", w.togglePause, func() bool { return w.paused }),
		add(theme.MediaFastForwardIcon(), "Full speed (F5)", w.toggleSpeed, func() bool { return w.fullSpeed }),
		gap(),
		add(icon("keyboard"), "Keyboard of the Lisa (F9)", w.toggleKeyboard, w.d.showsKeyboard),
		add(theme.ViewFullScreenIcon(), "Full screen ("+fullScreenKeyName+")", w.toggleFullScreen, nil),
	)
	right := container.NewHBox(
		add(theme.SettingsIcon(), "Settings (F4)", unlessAsking(at, w.showSettings), nil),
		add(icon("power"), "Turn off (F1)", unlessAsking(at, w.askToTurnOff), nil),
	)
	b.object = container.NewVBox(container.NewStack(
		canvas.NewRectangle(theme.Color(theme.ColorNameBackground)),
		container.NewBorder(nil, nil, left, right, b.text),
	), widget.NewSeparator())
	return b
}

func gap() fyne.CanvasObject { return container.NewPadded(widget.NewSeparator()) }

func light(circle *canvas.Circle) fyne.CanvasObject {
	return container.NewCenter(container.NewGridWrap(fyne.NewSize(11, 11), circle))
}

// lights are the ones over the screen when it is all there is
func (b *toolbar) lights() fyne.CanvasObject {
	row := container.NewHBox(light(b.fullFloppy))
	for _, lamp := range b.hardDisks {
		row.Add(light(lamp.fullCircle))
	}
	row.Add(container.NewStack(b.fullBack, container.NewPadded(b.fullNote)))
	return container.NewPadded(row)
}

func (b *toolbar) update(floppy bool, hardDisk func(file string) bool, diskette, state string) {
	paint := func(circle *canvas.Circle, on bool, lit, unlit color.Color) {
		want := unlit
		if on {
			want = lit
		}
		if circle.FillColor != want {
			circle.FillColor = want
			circle.Refresh()
		}
	}
	paint(b.floppy, floppy, floppyLight, noLight)
	paint(b.fullFloppy, floppy, floppyLight, color.Transparent)
	for _, lamp := range b.hardDisks {
		on := hardDisk(lamp.file)
		paint(lamp.circle, on, hardDiskLight, noLight)
		paint(lamp.fullCircle, on, hardDiskLight, color.Transparent)
	}
	if diskette == "" {
		diskette = "No diskette"
	}
	setLabel(b.diskette, diskette)
	for _, t := range b.tools {
		t.look()
	}
	b.state = state
	if b.note != "" && time.Now().After(b.noteUntil) {
		b.note = ""
	}
	b.tell()
	over := b.note
	if state != "" && state != fullSpeedState {
		over = strings.TrimSuffix(state+".  "+over, ".  ")
	}
	if over != b.overScreen {
		b.putOver(over)
	}
}

func setLabel(label *widget.Label, text string) {
	if label.Text != text {
		label.SetText(text)
	}
}

// tell has on the bar the most urgent there is to say
func (b *toolbar) tell() {
	text := b.about
	if text == "" {
		text = b.note
	}
	if text == "" {
		text = b.state
	}
	setLabel(b.text, text)
}

// putOver puts a text over the screen, which is all there is when it is full
func (b *toolbar) putOver(text string) {
	b.overScreen = text
	b.fullNote.Text = text
	b.fullBack.FillColor = color.Transparent
	if text != "" {
		b.fullBack.FillColor = color.NRGBA{A: 0xC0}
	}
	b.fullBack.Refresh()
	b.fullNote.Refresh()
}

// say tells something in passing
func (b *toolbar) say(text string) { b.sayFor(noteTime, text) }

func (b *toolbar) sayFor(long time.Duration, text string) {
	b.noteUntil = time.Now().Add(long)
	b.note = text
	b.tell()
}

/*
tool is a button of the bar. Unlike the ones of Fyne it never has the keyboard,
which is the Lisa's.
*/
type tool struct {
	widget.BaseWidget
	icon     *widget.Icon
	back     *canvas.Rectangle
	about    string
	action   func()
	isOn     func() bool
	onAbout  func(string)
	disabled bool
	hovered  bool
}

func newTool(icon fyne.Resource, about string, action func(), isOn func() bool) *tool {
	t := &tool{icon: widget.NewIcon(icon), back: canvas.NewRectangle(color.Transparent), about: about, action: action, isOn: isOn}
	t.back.CornerRadius = 4
	t.ExtendBaseWidget(t)
	return t
}

func (t *tool) CreateRenderer() fyne.WidgetRenderer {
	if t.disabled {
		t.icon.SetResource(theme.NewDisabledResource(t.icon.Resource))
	}
	return widget.NewSimpleRenderer(container.NewStack(t.back,
		container.NewCenter(container.NewGridWrap(fyne.NewSize(20, 20), t.icon))))
}

func (t *tool) MinSize() fyne.Size { return fyne.NewSize(34, 34) }

// look has the button as what it does is, on or off
func (t *tool) look() {
	var want color.Color = color.Transparent
	switch {
	case t.isOn != nil && t.isOn():
		want = theme.Color(theme.ColorNameSelection)
	case t.hovered && !t.disabled:
		want = theme.Color(theme.ColorNameHover)
	}
	if t.back.FillColor != want {
		t.back.FillColor = want
		t.back.Refresh()
	}
}

func (t *tool) Tapped(*fyne.PointEvent) {
	if !t.disabled {
		t.action()
		t.look()
	}
}

func (t *tool) MouseIn(*desktop.MouseEvent)    { t.hovered = true; t.look(); t.onAbout(t.about) }
func (t *tool) MouseMoved(*desktop.MouseEvent) {}
func (t *tool) MouseOut()                      { t.hovered = false; t.look(); t.onAbout("") }

// hint is something of the bar that says what it is while the mouse is on it
type hint struct {
	widget.BaseWidget
	object  fyne.CanvasObject
	about   string
	onAbout func(string)
}

func newHint(object fyne.CanvasObject, about string, onAbout func(string)) *hint {
	h := &hint{object: object, about: about, onAbout: onAbout}
	h.ExtendBaseWidget(h)
	return h
}

func (h *hint) CreateRenderer() fyne.WidgetRenderer { return widget.NewSimpleRenderer(h.object) }
func (h *hint) MinSize() fyne.Size                  { return fyne.NewSize(17, 34) }
func (h *hint) MouseIn(*desktop.MouseEvent)         { h.onAbout(h.about) }
func (h *hint) MouseMoved(*desktop.MouseEvent)      {}
func (h *hint) MouseOut()                           { h.onAbout("") }
