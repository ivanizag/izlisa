package main

import (
	"github.com/ivanizag/izlisa"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

/*
The mouse of the host as the mouse of the Lisa. The COPS only reports how far
the mouse moved, and the system keeps its own pointer, so the window holds the
host's pointer: a click on the window takes it, a right click gives it back.

The movement is in pixels of the window, which are 2 wide and 3 high for each
of the Lisa. The Office System moves its pointer a pixel for each count of
the mouse across, and 2 lines for 3 counts down: half the movement of the
host's pointer both ways is what puts the pointer of the Lisa where the
host's would be. The halves left over are kept for the next move. MacWorks on
the Macintosh XL, with its pixels 2 by 2, moves it a pixel a count both ways.
*/
type ebitenMouse struct {
	l *izlisa.Lisa

	countX, countY int // window pixels for a count of the mouse

	// screenHeight is where the screen ends: a click below it is on the
	// drawing of the keyboard, not for the mouse
	screenHeight int

	captured     bool
	lastX, lastY int
	restX, restY int
	down         bool
}

func newEbitenMouse(l *izlisa.Lisa, pixelWidth int, pixelHeight int,
	screenHeight int) *ebitenMouse {
	// A pixel across is a count; a line down is 3/2 counts, or one on the Mac
	countY := pixelHeight * 2 / 3
	if l.SquarePixels() {
		countY = pixelHeight
	}
	return &ebitenMouse{l: l, countX: pixelWidth, countY: countY,
		screenHeight: screenHeight}
}

func (m *ebitenMouse) update() {
	if !m.captured {
		_, y := ebiten.CursorPosition()
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) &&
			ebiten.IsFocused() && y < m.screenHeight {
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
			m.lastX, m.lastY = ebiten.CursorPosition()
			m.restX, m.restY = 0, 0
			m.captured = true
		}
		return
	}

	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) || !ebiten.IsFocused() {
		m.release()
		return
	}

	x, y := ebiten.CursorPosition()
	m.restX += x - m.lastX
	m.restY += y - m.lastY
	m.lastX, m.lastY = x, y
	dx, dy := m.restX/m.countX, m.restY/m.countY
	m.restX -= dx * m.countX
	m.restY -= dy * m.countY
	if dx != 0 || dy != 0 {
		m.l.MouseMove(dx, dy)
	}

	m.button(ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft))
}

func (m *ebitenMouse) button(down bool) {
	if down != m.down {
		m.l.MouseButton(down)
		m.down = down
	}
}

func (m *ebitenMouse) release() {
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
	m.captured = false
	m.button(false)
}

func (m *ebitenMouse) hint() string {
	if m.captured {
		return "right click releases the mouse"
	}
	return "click to use the mouse"
}
