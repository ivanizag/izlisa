package main

import (
	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/hand"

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

With -mouse follow nothing is held: the hand takes the pointer of the Lisa to
where the host's is. A system that doesn't tell where its pointer is has it
pushed as much as the host's moves.
*/
type ebitenMouse struct {
	l *izlisa.Lisa

	countX, countY int // window pixels for a count of the mouse

	pixelWidth, pixelHeight int

	// screenHeight is where the screen ends: a click below it is on the
	// drawing of the keyboard, not for the mouse
	screenHeight int

	// hand is there only to follow, and visible is the host's pointer then
	hand    *hand.Hand
	visible bool

	captured     bool
	lastX, lastY int
	restX, restY int
	down         bool
}

func newEbitenMouse(l *izlisa.Lisa, pixelWidth int, pixelHeight int,
	screenHeight int, follow bool) *ebitenMouse {
	// A pixel across is a count; a line down is 3/2 counts, or one on the Mac
	countY := pixelHeight * 2 / 3
	if l.SquarePixels() {
		countY = pixelHeight
	}
	m := &ebitenMouse{l: l, countX: pixelWidth, countY: countY,
		pixelWidth: pixelWidth, pixelHeight: pixelHeight,
		screenHeight: screenHeight, visible: true}
	if follow {
		m.hand = hand.New(l)
	}
	return m
}

// frame is to be called before each frame of the Lisa
func (m *ebitenMouse) frame() {
	if m.hand != nil {
		m.hand.Frame()
	}
}

// follow has the pointer of the Lisa where the host's is
func (m *ebitenMouse) follow(paused bool) {
	x, y := ebiten.CursorPosition()
	width, height := m.l.ScreenSize()
	in := x >= 0 && y >= 0 && x < width*m.pixelWidth && y < m.screenHeight
	// The host's pointer would be on top of the Lisa's
	m.show(!in || paused || !m.hand.Points())
	if paused || !ebiten.IsFocused() {
		if m.down {
			m.hand.LetGo()
			m.down = false
		}
		m.captured = false
		return
	}
	if !in && !m.down {
		m.captured = false
		return
	}

	x = min(max(x/m.pixelWidth, 0), width-1)
	y = min(max(y/m.pixelHeight, 0), height-1)
	// captured is that lastX and lastY are of this stay on the screen
	if !m.captured || x != m.lastX || y != m.lastY {
		if m.hand.Points() {
			m.hand.Point(x, y)
		} else if m.captured {
			m.hand.Push(x-m.lastX, y-m.lastY)
		}
		m.lastX, m.lastY, m.captured = x, y, true
	}
	down := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	if down && !m.down && !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		// It was pressed out of the screen
		return
	}
	if down != m.down {
		m.hand.Button(down)
		m.down = down
	}
}

func (m *ebitenMouse) show(visible bool) {
	if visible == m.visible {
		return
	}
	m.visible = visible
	if visible {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
	} else {
		ebiten.SetCursorMode(ebiten.CursorModeHidden)
	}
}

func (m *ebitenMouse) update(paused bool) {
	if m.hand != nil {
		m.follow(paused)
		return
	}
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
	if m.hand != nil {
		return ""
	}
	if m.captured {
		return "right click releases the mouse"
	}
	return "click to use the mouse"
}
