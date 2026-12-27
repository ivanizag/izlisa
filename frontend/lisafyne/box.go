package main

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

/*
box is a dialog that takes the keys: Escape is Cancel or Close, and Return the
button that stands out. What loses something has no key, but for Tab to get to it.
*/
type box struct {
	*dialog.CustomDialog
	window  fyne.Window
	buttons []*button
	overlay fyne.CanvasObject
}

// boxes are the ones that are open, the last one last
var boxes []*box

func newBox(title string, content fyne.CanvasObject, window fyne.Window) *box {
	b := &box{CustomDialog: dialog.NewCustomWithoutButtons(title, content, window), window: window}
	b.SetOnClosed(func() {
		boxes = slices.DeleteFunc(boxes, func(other *box) bool { return other == b })
	})
	return b
}

// newNote is a box with only the button to close it
func newNote(title, dismiss string, content fyne.CanvasObject, window fyne.Window) *box {
	b := newBox(title, content, window)
	b.answers(newButton(dismiss, b.Hide))
	return b
}

func (b *box) answers(buttons ...*button) {
	b.buttons = buttons
	var all []fyne.CanvasObject
	for _, one := range buttons {
		all = append(all, one)
	}
	b.SetButtons(all)
}

func (b *box) Show() {
	b.CustomDialog.Show()
	c := b.window.Canvas()
	b.overlay = c.Overlays().Top()
	boxes = append(boxes, b)
	c.SetOnTypedKey(func(e *fyne.KeyEvent) { typedInBox(c, e) })
}

// boxOver is the box in front of a window, or nil
func boxOver(c fyne.Canvas) *box {
	if top := c.Overlays().Top(); top != nil {
		for _, b := range boxes {
			if b.overlay == top {
				return b
			}
		}
	}
	return nil
}

func typedInBox(c fyne.Canvas, e *fyne.KeyEvent) {
	b := boxOver(c)
	if b == nil {
		return
	}
	switch e.Name {
	case fyne.KeyEscape:
		b.press(func(one *button) bool { return one.Text == "Cancel" || one.Text == "Close" })
	case fyne.KeyReturn, fyne.KeyEnter:
		if !b.press(func(one *button) bool { return one.Importance == widget.HighImportance }) && len(b.buttons) == 1 {
			b.press(func(one *button) bool { return one.Text == "Close" })
		}
	}
}

func (b *box) press(which func(*button) bool) bool {
	at := slices.IndexFunc(b.buttons, which)
	if at < 0 || b.buttons[at].Disabled() {
		return false
	}
	b.buttons[at].OnTapped()
	return true
}

// closeBoxes takes away the ones over a window, that ask about what is no more
func closeBoxes(window fyne.Window) {
	for _, b := range slices.Backward(slices.Clone(boxes)) {
		if b.window == window {
			b.Hide()
		}
	}
}

// unlessAsking is for what opens a box from a menu: one is enough
func unlessAsking(window func() fyne.Window, action func()) func() {
	return func() {
		if boxOver(window().Canvas()) == nil {
			action()
		}
	}
}

// tell says something in a box
func tell(title, text string, window fyne.Window) {
	b := newNote(title, "Close", container.NewVScroll(wrapped(text)), window)
	b.Resize(fyne.NewSize(460, 200))
	b.Show()
}

// button is one that Return presses too when it has the focus. Escape goes to
// the box it is in.
type button struct{ widget.Button }

func newButton(label string, action func()) *button {
	return newIconButton(label, nil, action)
}

func newIconButton(label string, icon fyne.Resource, action func()) *button {
	b := &button{widget.Button{Text: label, Icon: icon, OnTapped: action}}
	b.ExtendBaseWidget(b)
	return b
}

func (b *button) TypedKey(e *fyne.KeyEvent) {
	switch e.Name {
	case fyne.KeyReturn, fyne.KeyEnter:
		b.Tapped(nil)
	case fyne.KeyEscape:
		passKey(b, e)
	default:
		b.Button.TypedKey(e)
	}
}

// line is a place to type a line. Escape, and Return if nothing else is done with
// it, go to the box it is in.
type line struct{ widget.Entry }

func newLine(text string) *line {
	l := &line{}
	l.ExtendBaseWidget(l)
	l.SetText(text)
	return l
}

func (l *line) TypedKey(e *fyne.KeyEvent) {
	isReturn := e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter
	if e.Name == fyne.KeyEscape || isReturn && l.OnSubmitted == nil {
		passKey(l, e)
		return
	}
	l.Entry.TypedKey(e)
}

func passKey(from fyne.CanvasObject, e *fyne.KeyEvent) {
	if c := fyne.CurrentApp().Driver().CanvasForObject(from); c != nil {
		typedInBox(c, e)
	}
}

/*
look is the theme of Fyne with what has the focus easy to see, also on a button
of its colour, and with what is disabled easy to read.
*/
type look struct{ fyne.Theme }

func (l look) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	light := variant == theme.VariantLight
	switch {
	case name == theme.ColorNameFocus && light:
		return color.NRGBA{A: 0x50}
	case name == theme.ColorNameFocus:
		return color.NRGBA{0xFF, 0xFF, 0xFF, 0x60}
	case name == theme.ColorNameDisabled && light:
		return color.NRGBA{0x8C, 0x8C, 0x8C, 0xFF}
	case name == theme.ColorNameDisabled:
		return color.NRGBA{0x84, 0x84, 0x88, 0xFF}
	}
	return l.Theme.Color(name, variant)
}
