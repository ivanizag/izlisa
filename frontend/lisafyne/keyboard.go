package main

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// The colours of the drawing of the other frontends
var (
	caseColor  = color.NRGBA{0xC9, 0xC3, 0xB2, 0xFF}
	keyColor   = color.NRGBA{0xEE, 0xEA, 0xDE, 0xFF}
	downColor  = color.NRGBA{0x3A, 0x37, 0x32, 0xFF}
	labelColor = color.NRGBA{0x20, 0x1E, 0x1B, 0xFF}
)

var modifiers = []string{"Shift", "Option", "OptionRight", "Apple", alphaLock}

/*
keyboard is the keyboard of the Lisa, to click its keys. Shift, Option and Apple
stay down until the next key is clicked, and Alpha Lock locks. The keys show
what they type, also with what is held on the keyboard of the computer.
*/
type keyboard struct {
	widget.BaseWidget
	m    *bridge.Machine
	keys []drawnKey

	// clicked is the key under the button, and latched the modifiers left down
	clicked string
	latched []string
	// held are the keys down on the keyboard of the computer
	held map[string]int
	// touched is that the mouse has just been used on it, which takes the focus
	// from the screen
	touched bool
	// paused is that the Lisa is stopped, and no key gets to it
	paused bool
}

type drawnKey struct {
	bridge.Key
	cap   *canvas.Rectangle
	label *canvas.Text
}

func newKeyboard(m *bridge.Machine) *keyboard {
	k := &keyboard{m: m, held: map[string]int{}}
	for i := range m.KeyCount() {
		key := drawnKey{Key: *m.Key(i), cap: canvas.NewRectangle(keyColor), label: canvas.NewText("", labelColor)}
		key.cap.CornerRadius = 3
		key.label.Alignment = fyne.TextAlignCenter
		k.keys = append(k.keys, key)
	}
	k.ExtendBaseWidget(k)
	k.show()
	return k
}

// put has a key down or up on the Lisa, as two of the computer can be the same
// one: the Shifts
func (k *keyboard) put(name string, down bool) {
	if !k.isDown(name) || down {
		k.m.PutKey(name, down)
	}
	k.show()
}

func (k *keyboard) isDown(name string) bool {
	return k.clicked == name || k.held[name] > 0 || slices.Contains(k.latched, name)
}

// hold has a key of the computer down or up
func (k *keyboard) hold(name string, down bool) {
	if name == alphaLock {
		if down {
			k.toggle(alphaLock)
		}
		return
	}
	if down {
		k.held[name]++
	} else if k.held[name] == 0 {
		// It went down before the Lisa had the keyboard
		return
	} else if k.held[name]--; k.held[name] == 0 {
		delete(k.held, name)
	}
	k.put(name, down)
	if !down && !slices.Contains(modifiers, name) {
		k.unlatch()
	}
}

func (k *keyboard) toggle(name string) {
	if at := slices.Index(k.latched, name); at >= 0 {
		k.latched = slices.Delete(k.latched, at, at+1)
		k.put(name, false)
	} else {
		k.latched = append(k.latched, name)
		k.put(name, true)
	}
}

// unlatch lets go of the modifiers clicked, but for Alpha Lock
func (k *keyboard) unlatch() {
	for _, name := range slices.Clone(k.latched) {
		if name != alphaLock {
			k.toggle(name)
		}
	}
}

// letGo lets go of all that somebody is holding
func (k *keyboard) letGo() {
	k.release()
	k.letGoHeld()
	k.unlatch()
}

// letGoHeld lets go of what is held on the keyboard of the computer, and not of
// what is on this one
func (k *keyboard) letGoHeld() {
	for name := range k.held {
		delete(k.held, name)
		k.put(name, false)
	}
}

// forgetLock is for when the Lisa was told to let go of Alpha Lock, as a paste
// does
func (k *keyboard) forgetLock() {
	k.latched = slices.DeleteFunc(k.latched, func(name string) bool { return name == alphaLock })
	k.show()
}

func (k *keyboard) release() {
	if name := k.clicked; name != "" {
		k.clicked = ""
		k.put(name, false)
		k.unlatch()
	}
}

// show draws the keys as they are
func (k *keyboard) show() {
	shift, option := k.isDown("Shift"), k.isDown("Option") || k.isDown("OptionRight")
	lock := k.isDown(alphaLock)
	for i, key := range k.keys {
		fill, ink := keyColor, labelColor
		if k.isDown(key.Name) {
			fill, ink = downColor, keyColor
		}
		text := k.m.KeyLabel(i, shift, lock, option)
		if key.cap.FillColor != fill {
			key.cap.FillColor = fill
			key.cap.Refresh()
		}
		if key.label.Text != text || key.label.Color != ink {
			key.label.Text, key.label.Color = text, ink
			k.fit(key)
			key.label.Refresh()
		}
	}
}

// fit has the label of a key fit in it
func (k *keyboard) fit(key drawnKey) {
	size := float32(15)
	if len([]rune(key.label.Text)) > 1 {
		size = 10
	}
	room := key.cap.Size()
	if room.Width <= 0 {
		return
	}
	size = min(size, room.Height*0.6)
	if wide := fyne.MeasureText(key.label.Text, size, key.label.TextStyle).Width; wide > room.Width-2 {
		size *= (room.Width - 2) / wide
	}
	key.label.TextSize = max(size, 5)
	high := key.label.MinSize().Height
	key.label.Move(key.cap.Position().AddXY(0, (room.Height-high)/2))
	key.label.Resize(fyne.NewSize(room.Width, high))
}

// The widget

// The size of a letter key: the least, and the most
const (
	smallestKey = 24
	widestKey   = 44
)

// unit is the size of a letter key, and where the keys start
func (k *keyboard) unit(size fyne.Size) (float32, fyne.Position) {
	columns := k.columns()
	unit := min(size.Width/columns, size.Height/float32(bridge.KeyRows()), widestKey)
	return unit, fyne.NewPos((size.Width-unit*columns)/2, (size.Height-unit*float32(bridge.KeyRows()))/2)
}

func (k *keyboard) columns() float32 {
	columns := 1.0
	for _, key := range k.keys {
		columns = max(columns, key.X+key.W)
	}
	return float32(columns)
}

func (k *keyboard) CreateRenderer() fyne.WidgetRenderer {
	r := &keyboardRenderer{k: k, back: canvas.NewRectangle(caseColor)}
	r.objects = []fyne.CanvasObject{r.back}
	for _, key := range k.keys {
		r.objects = append(r.objects, key.cap, key.label)
	}
	return r
}

type keyboardRenderer struct {
	k       *keyboard
	back    *canvas.Rectangle
	objects []fyne.CanvasObject
}

func (r *keyboardRenderer) Layout(size fyne.Size) {
	const gap = 1.5
	r.back.Resize(size)
	unit, corner := r.k.unit(size)
	for _, key := range r.k.keys {
		key.cap.Move(corner.AddXY(float32(key.X)*unit+gap, float32(key.Y)*unit+gap))
		key.cap.Resize(fyne.NewSize(float32(key.W)*unit-2*gap, float32(key.H)*unit-2*gap))
		r.k.fit(key)
	}
}

func (r *keyboardRenderer) MinSize() fyne.Size {
	return fyne.NewSize(r.k.columns()*smallestKey, float32(bridge.KeyRows())*(smallestKey+6))
}
func (r *keyboardRenderer) Refresh()                     { canvas.Refresh(r.k) }
func (r *keyboardRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *keyboardRenderer) Destroy()                     {}

func (k *keyboard) keyAt(at fyne.Position) string {
	unit, corner := k.unit(k.Size())
	x, y := float64((at.X-corner.X)/unit), float64((at.Y-corner.Y)/unit)
	for _, key := range k.keys {
		if x >= key.X && x < key.X+key.W && y >= key.Y && y < key.Y+key.H {
			return key.Name
		}
	}
	return ""
}

var (
	_ desktop.Mouseable = (*keyboard)(nil)
	_ fyne.Draggable    = (*keyboard)(nil)
)

func (k *keyboard) MouseDown(e *desktop.MouseEvent) {
	k.touched = true
	name := k.keyAt(e.Position)
	switch {
	case k.paused || name == "" || e.Button != desktop.MouseButtonPrimary:
	case slices.Contains(modifiers, name):
		k.toggle(name)
	default:
		k.clicked = name
		k.put(name, true)
	}
}

func (k *keyboard) MouseUp(*desktop.MouseEvent) {
	k.touched = true
	k.release()
}

// Dragged is here to be told of the button when it is let go out of it
func (k *keyboard) Dragged(*fyne.DragEvent) {}
func (k *keyboard) DragEnd()                { k.release() }
