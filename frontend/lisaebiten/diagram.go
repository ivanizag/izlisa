package main

import (
	"bytes"
	"image/color"
	"math"
	"unicode/utf8"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/lisalayout"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/examples/resources/fonts"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

/*
A drawing of the Lisa's keyboard under its screen, with the keys where they
are on the real one, to be clicked on. It follows izmac's.

A key goes down when it is clicked and comes up when the button is let go.
Shift, Option and the Apple key could not be held while clicking something
else, so a click leaves them down until the next key that is not one of them
has come up, and a click on them again lets them go. Alpha Lock stays down
until it is clicked again, as the real key does, and is the same lock as the
caps lock of the host.

Keys held on the keyboard of the host are drawn down too, so it shows which
key of the Lisa a key of the host is. Each key shows what it types: the
letters small, or capital with Shift or Alpha Lock, and the other character
of a key with Shift, held on either keyboard.
*/
type keyboardDiagram struct {
	l        *izlisa.Lisa
	keyboard *ebitenKeyboard
	source   *text.GoTextFaceSource
	faces    map[float64]*text.GoTextFace
	keys     []lisalayout.Key

	shown bool

	// top is where the diagram starts, the bottom of the screen, and width
	// and height its size, in the pixels of the layout
	top    int
	width  int
	height int

	// originX and originY are where the keys start, unit the size of a key
	originX float64
	originY float64
	unit    float64

	// clicked is the key the button is holding down, or -1
	clicked int

	// latched are the modifiers left down by a click, by name
	latched map[string]bool
}

const (
	diagramMargin = 16

	// The labels are a share of the key's size: a character large, as on
	// the keycaps, and a word as Backspace smaller, and smaller still if it
	// doesn't fit in the key with diagramLabelMargin on each side
	diagramCharSize    = 0.42
	diagramWordSize    = 0.26
	diagramLabelMargin = 0.1
)

var (
	diagramCaseColor   = color.RGBA{0xc9, 0xc3, 0xb2, 0xff}
	diagramBorderColor = color.RGBA{0x5a, 0x55, 0x4c, 0xff}
	diagramKeyColor    = color.RGBA{0xee, 0xea, 0xde, 0xff}
	diagramDownColor   = color.RGBA{0x3a, 0x37, 0x32, 0xff}
	diagramLabelColor  = color.RGBA{0x20, 0x1e, 0x1b, 0xff}
	diagramDownLabel   = color.RGBA{0xf4, 0xf1, 0xe8, 0xff}
)

// diagramModifiers are the keys a click leaves down
var diagramModifiers = map[string]bool{
	"Shift": true, "Option": true, "OptionRight": true, "Apple": true,
}

func newKeyboardDiagram(l *izlisa.Lisa, keyboard *ebitenKeyboard, layout []lisalayout.Key,
	top int, width int) (*keyboardDiagram, error) {
	source, err := text.NewGoTextFaceSource(bytes.NewReader(fonts.MPlus1pRegular_ttf))
	if err != nil {
		return nil, err
	}
	d := &keyboardDiagram{
		l:        l,
		keyboard: keyboard,
		source:   source,
		faces:    map[float64]*text.GoTextFace{},
		keys:     layout,
		top:      top,
		width:    width,
		clicked:  -1,
		latched:  map[string]bool{},
	}
	d.unit = math.Floor((float64(width) - 2*diagramMargin) / lisalayout.FullWidth)
	d.height = int(d.unit*lisalayout.Rows) + 2*diagramMargin
	d.originX = math.Floor((float64(width) - d.unit*lisalayout.FullWidth) / 2)
	d.originY = float64(top + diagramMargin)
	return d, nil
}

// visibleHeight is how much the diagram adds to the window
func (d *keyboardDiagram) visibleHeight() int {
	if !d.shown {
		return 0
	}
	return d.height
}

// toggle shows or hides the diagram, and makes the window taller or shorter
// by as much at the scale it is at, so that the screen stays its size
func (d *keyboardDiagram) toggle() {
	before := d.top + d.visibleHeight()
	d.shown = !d.shown
	if !d.shown {
		d.releaseAll()
	}
	after := d.top + d.visibleHeight()

	if ebiten.IsFullscreen() {
		return
	}
	w, h := ebiten.WindowSize()
	ebiten.SetWindowSize(w, int(math.Round(float64(h)*float64(after)/float64(before))))
}

// update takes the clicks on the diagram
func (d *keyboardDiagram) update() {
	if !d.shown {
		return
	}
	if !ebiten.IsFocused() {
		d.releaseAll()
		return
	}

	// The key is held while the button is, wherever the pointer goes
	if d.clicked >= 0 && !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		d.release()
	}

	x, y := ebiten.CursorPosition()
	if y >= d.top && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if i := d.keyAt(float64(x), float64(y)); i >= 0 {
			d.press(i)
		}
	}
}

func (d *keyboardDiagram) code(name string) uint8 {
	return lisalayout.Codes[name]
}

// press puts a key down, or a modifier left down by an earlier click up
func (d *keyboardDiagram) press(i int) {
	name := d.keys[i].Name
	if name == "AlphaLock" {
		d.keyboard.toggleAlphaLock()
		return
	}
	if diagramModifiers[name] {
		down := !d.latched[name]
		d.l.KeyEvent(d.code(name), down)
		if down {
			d.latched[name] = true
		} else {
			delete(d.latched, name)
		}
		return
	}
	d.l.KeyEvent(d.code(name), true)
	d.clicked = i
}

// release lets go of the key the button held, then of the modifiers that
// were waiting for it
func (d *keyboardDiagram) release() {
	d.l.KeyEvent(d.code(d.keys[d.clicked].Name), false)
	d.clicked = -1
	d.releaseModifiers()
}

func (d *keyboardDiagram) releaseModifiers() {
	for name := range d.latched {
		d.l.KeyEvent(d.code(name), false)
		delete(d.latched, name)
	}
}

// releaseAll lets go of what the diagram holds, for when the window loses
// the focus or the diagram is hidden. Alpha Lock stays: it is a lock.
func (d *keyboardDiagram) releaseAll() {
	if d.clicked >= 0 {
		d.l.KeyEvent(d.code(d.keys[d.clicked].Name), false)
		d.clicked = -1
	}
	d.releaseModifiers()
}

// keyAt is the key under a point of the window, or -1
func (d *keyboardDiagram) keyAt(x float64, y float64) int {
	return lisalayout.At(d.keys, (x-d.originX)/d.unit, (y-d.originY)/d.unit)
}

// place is where a part of a key goes in the window, gap included
func (d *keyboardDiagram) place(p lisalayout.Rect) (float64, float64, float64, float64) {
	return d.originX + p.X*d.unit, d.originY + p.Y*d.unit, p.W * d.unit, p.H * d.unit
}

func (d *keyboardDiagram) draw(dst *ebiten.Image) {
	if !d.shown {
		return
	}
	vector.FillRect(dst, 0, float32(d.top), float32(d.width), float32(d.height),
		diagramCaseColor, false)

	// The keys show what they type, with Shift and Option down on either
	// keyboard
	held := d.keyboard.held()
	shift := d.latched["Shift"] || held[d.code("Shift")]
	option := d.latched["Option"] || d.latched["OptionRight"] ||
		held[d.code("Option")] || held[d.code("OptionRight")]
	for i, key := range d.keys {
		down := i == d.clicked || d.latched[key.Name] || held[d.code(key.Name)]
		d.drawKey(dst, key, key.Typed(shift, d.keyboard.alphaLock, option),
			key.Dead(shift, option), down)
	}
}

// drawKey draws a key with its label; an accent that waits for the next key
// over a dotted square, as on the Lisa's keycaps
func (d *keyboardDiagram) drawKey(dst *ebiten.Image, key lisalayout.Key, label string,
	dead bool, down bool) {
	fill, ink := diagramKeyColor, diagramLabelColor
	if down {
		fill, ink = diagramDownColor, diagramDownLabel
	}
	for _, p := range key.Parts {
		x, y, w, h := d.place(p)
		vector.FillRect(dst, float32(x+2), float32(y+2), float32(w-4), float32(h-4),
			diagramBorderColor, false)
		vector.FillRect(dst, float32(x+4), float32(y+4), float32(w-8), float32(h-8),
			fill, false)
	}

	x, y, w, h := d.place(key.Parts[len(key.Parts)-1])
	face := d.labelFace(label, w)
	op := &text.DrawOptions{}
	op.GeoM.Translate(x+w/2, y+h/2)
	if dead {
		op.GeoM.Translate(0, -d.unit*0.1)
	}
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	op.ColorScale.ScaleWithColor(ink)
	text.Draw(dst, label, face, op)
	if dead {
		side := d.unit * 0.22
		left, top := x+w/2-side/2, y+h/2+d.unit*0.05
		for i := 0.0; i < 4; i++ {
			at := i * side / 4
			for _, dot := range [][2]float64{{left + at, top}, {left + side, top + at},
				{left + side - at, top + side}, {left, top + side - at}} {
				vector.FillRect(dst, float32(dot[0]), float32(dot[1]), 1.5, 1.5, ink, false)
			}
		}
	}
}

// labelFace is the face of a label on a key of a width: large for a
// character, smaller for a word, and as small as it takes to fit
func (d *keyboardDiagram) labelFace(label string, width float64) *text.GoTextFace {
	size := math.Round(d.unit * diagramWordSize)
	if utf8.RuneCountInString(label) == 1 {
		size = math.Round(d.unit * diagramCharSize)
	}
	room := width - 2*diagramLabelMargin*d.unit
	for size > 1 {
		face := d.face(size)
		if w, _ := text.Measure(label, face, 0); w <= room {
			return face
		}
		size--
	}
	return d.face(size)
}

// face is the font of the labels at a size, kept for the next frames
func (d *keyboardDiagram) face(size float64) *text.GoTextFace {
	face, ok := d.faces[size]
	if !ok {
		face = &text.GoTextFace{Source: d.source, Size: size}
		d.faces[size] = face
	}
	return face
}
