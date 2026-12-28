package main

import (
	"bytes"
	"image"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

/*
screen is the screen of a Lisa, with the mouse and the keyboard of the computer
on it: it is as big as fits with the shape of its pixels.
*/
type screen struct {
	widget.BaseWidget
	m *bridge.Machine

	// native is the screen as the Lisa has it, and tall the same with each
	// pixel made of 2 by 3, or 2 by 2 on the Macintosh XL
	native, tall *image.RGBA
	last         []byte
	image        *canvas.Image

	// pressed is whether the button is down, and at where the mouse was, to
	// push the pointer where it can't be placed
	pressed bool
	at      fyne.Position
	hasAt   bool

	// paused is that the Lisa is stopped, and nothing gets to it
	paused bool

	// captures is that the mouse is only for the Lisa after a click, that
	// onCapture is told of, and not when it goes over the screen
	captures  bool
	onCapture func()

	// onKey is told of the keys of the computer
	onKey func(event *fyne.KeyEvent, down bool)
	// onLeft is told that the keyboard went elsewhere
	onLeft func()
}

// across is how many dots of tall go to a pixel, and down depends on its shape
const across = 2

func newScreen(m *bridge.Machine) *screen {
	bounds := image.Rect(0, 0, m.Width(), m.Height())
	s := &screen{
		m:      m,
		native: image.NewRGBA(bounds),
		tall:   image.NewRGBA(image.Rect(0, 0, m.Width()*across, m.Height()*down(m))),
		last:   make([]byte, m.Width()*m.Height()*4),
	}
	s.image = canvas.NewImageFromImage(s.tall)
	s.ExtendBaseWidget(s)
	s.refreshPicture(true)
	return s
}

func down(m *bridge.Machine) int {
	return int(m.PixelHeight()*across + 0.5)
}

// shape is the size it is drawn at for a size of a pixel
func (s *screen) shape() fyne.Size {
	return fyne.NewSize(float32(s.m.Width()), float32(float64(s.m.Height())*s.m.PixelHeight()))
}

// refreshPicture draws what the Lisa has on its screen, if it is not as it was
func (s *screen) refreshPicture(always bool) {
	s.m.ReadScreen(s.native.Pix)
	if !always && bytes.Equal(s.last, s.native.Pix) {
		return
	}
	copy(s.last, s.native.Pix)
	stretch(s.native, s.tall)
	s.image.Refresh()
}

// stretch draws each pixel of an image as several of another
func stretch(from, to *image.RGBA) {
	columns, rows := to.Rect.Dx()/from.Rect.Dx(), to.Rect.Dy()/from.Rect.Dy()
	for y := range from.Rect.Dy() {
		line := to.Pix[y*rows*to.Stride : (y*rows+1)*to.Stride]
		source := from.Pix[y*from.Stride : (y+1)*from.Stride]
		for x := 0; x < len(source); x += 4 {
			for i := range columns {
				copy(line[(x*columns)+i*4:], source[x:x+4])
			}
		}
		for i := 1; i < rows; i++ {
			copy(to.Pix[(y*rows+i)*to.Stride:], line)
		}
	}
}

// The widget

func (s *screen) CreateRenderer() fyne.WidgetRenderer {
	return &screenRenderer{s}
}

type screenRenderer struct{ s *screen }

func (r *screenRenderer) Layout(size fyne.Size) {
	at, fits := r.s.place(size)
	r.s.image.Move(at)
	r.s.image.Resize(fits)
	// Whole dots are drawn as they are, and the rest softened
	r.s.image.ScaleMode = canvas.ImageScaleSmooth
	if c := fyne.CurrentApp().Driver().CanvasForObject(r.s); c != nil {
		wide := fits.Width * c.Scale() / float32(r.s.tall.Rect.Dx())
		if near(wide, float32(int(wide+0.5))) && wide > 0.5 {
			r.s.image.ScaleMode = canvas.ImageScalePixels
		}
	}
}

func near(a, b float32) bool { return a-b < 0.002 && b-a < 0.002 }

func (r *screenRenderer) MinSize() fyne.Size {
	return r.s.shape().Subtract(fyne.NewSize(r.s.shape().Width/2, r.s.shape().Height/2))
}
func (r *screenRenderer) Refresh()                     { r.s.image.Refresh() }
func (r *screenRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.s.image} }
func (r *screenRenderer) Destroy()                     {}

// place is where the picture goes in a size, in the middle
func (s *screen) place(size fyne.Size) (fyne.Position, fyne.Size) {
	shape := s.shape()
	scale := min(size.Width/shape.Width, size.Height/shape.Height)
	fits := fyne.NewSize(shape.Width*scale, shape.Height*scale)
	return fyne.NewPos((size.Width-fits.Width)/2, (size.Height-fits.Height)/2), fits
}

// pixel is the one of the Lisa at a place, the closest if it is out
func (s *screen) pixel(at fyne.Position) (int, int) {
	corner, fits := s.place(s.Size())
	x := int((at.X - corner.X) / fits.Width * float32(s.m.Width()))
	y := int((at.Y - corner.Y) / fits.Height * float32(s.m.Height()))
	return min(max(x, 0), s.m.Width()-1), min(max(y, 0), s.m.Height()-1)
}

// dotsPerPixel is how much the mouse moves over a pixel of the Lisa, as the
// window counts it
func (s *screen) dotsPerPixel() movement {
	_, fits := s.place(s.Size())
	scale := float32(1)
	if c := fyne.CurrentApp().Driver().CanvasForObject(s); c != nil {
		scale = c.Scale()
	}
	return movement{float64(fits.Width * scale / float32(s.m.Width())), float64(fits.Height * scale / float32(s.m.Height()))}
}

// The mouse

var (
	_ desktop.Hoverable  = (*screen)(nil)
	_ desktop.Mouseable  = (*screen)(nil)
	_ desktop.Cursorable = (*screen)(nil)
	_ fyne.Draggable     = (*screen)(nil)
	_ desktop.Keyable    = (*screen)(nil)
)

func (s *screen) point(at fyne.Position) {
	if s.paused || s.captures {
		return
	}
	x, y := s.pixel(at)
	if s.m.IsPlaced() {
		s.m.Point(x, y)
	} else if s.hasAt {
		beforeX, beforeY := s.pixel(s.at)
		if x != beforeX || y != beforeY {
			s.m.Push(x-beforeX, y-beforeY)
		}
	}
	s.at, s.hasAt = at, true
}

func (s *screen) button(pressed bool) {
	if s.pressed != pressed {
		s.pressed = pressed
		s.m.Button(pressed)
	}
}

func (s *screen) MouseIn(e *desktop.MouseEvent)    { s.hasAt = false; s.point(e.Position) }
func (s *screen) MouseMoved(e *desktop.MouseEvent) { s.point(e.Position) }
func (s *screen) MouseOut()                        { s.hasAt = false }

func (s *screen) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary && !s.paused {
		if s.captures {
			s.onCapture()
			return
		}
		s.point(e.Position)
		s.button(true)
	}
}

func (s *screen) MouseUp(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary {
		s.button(false)
	}
}

// Dragged follows the mouse out of the screen while the button is down
func (s *screen) Dragged(e *fyne.DragEvent) { s.point(e.Position) }
func (s *screen) DragEnd()                  { s.button(false) }

/*
nothing is a pointer with nothing in it. The HiddenCursor of Fyne does not do: to
have the pointer back when it gets out of the screen X11 lets go of the mouse, in
the middle of a drag, and nobody is told that the button goes up.
*/
type nothing struct{ empty image.Image }

func (n *nothing) Image() (image.Image, int, int) { return n.empty, 0, 0 }

var noPointer = &nothing{image.NewNRGBA(image.Rect(0, 0, 16, 16))}

// Cursor hides the one of the computer over that of the Lisa
func (s *screen) Cursor() desktop.Cursor {
	if !s.captures && !s.paused && s.m.IsPlaced() {
		return noPointer
	}
	return desktop.DefaultCursor
}

// The keyboard

func (s *screen) KeyDown(e *fyne.KeyEvent)  { s.onKey(e, true) }
func (s *screen) KeyUp(e *fyne.KeyEvent)    { s.onKey(e, false) }
func (s *screen) FocusGained()              {}
func (s *screen) FocusLost()                { s.onLeft() }
func (s *screen) TypedRune(rune)            {}
func (s *screen) TypedKey(e *fyne.KeyEvent) {}

// AcceptsTab has Tab go to the Lisa
func (s *screen) AcceptsTab() bool { return true }
