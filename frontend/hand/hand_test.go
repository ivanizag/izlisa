package hand

import "testing"

// system is a Lisa as the hand sees it: the mouse is reported some frames
// after it is moved, and stretched as LIBHW or the Macintosh do
type system struct {
	mac    bool
	hidden bool
	x, y   int
	dx, dy int
	delay  int

	frame   int
	buttons []press
}

type press struct {
	down        bool
	frame, x, y int
}

func (s *system) Pointer() (int, int, bool) { return s.x, s.y, !s.hidden }
func (s *system) SquarePixels() bool        { return s.mac }
func (s *system) MouseMove(dx, dy int)      { s.dx += dx; s.dy += dy }
func (s *system) MouseButton(down bool) {
	s.buttons = append(s.buttons, press{down, s.frame, s.x, s.y})
}

func (s *system) run() {
	s.frame++
	if s.frame%s.delay != 0 || s.dx == 0 && s.dy == 0 {
		return
	}
	dx, dy := s.dx, s.dy
	s.dx, s.dy = 0, 0
	sum := abs(dx) + abs(dy)
	width, height := 720, 364
	switch {
	case s.mac:
		width, height = 608, 431
		if sum > 4 {
			dx, dy = dx*2, dy*2
		}
	case sum <= 8:
		dy = dy*5 + 2
		if dy >= 0 {
			dy += 3
		}
		dy >>= 3
	default:
		dx *= 3
		if dx >= 0 {
			dx++
		}
		dx >>= 1
	}
	s.x = max(0, min(width-1, s.x+dx))
	s.y = max(0, min(height-1, s.y+dy))
}

func run(h *Hand, s *system, frames int) {
	for range frames {
		h.Frame()
		s.run()
	}
}

func TestPointArrives(t *testing.T) {
	for _, s := range []*system{{delay: 1}, {delay: 2}, {mac: true, delay: 1}} {
		h := New(s)
		h.Frame()
		for _, p := range [][2]int{{0, 0}, {607, 363}, {1, 362}, {300, 200}, {301, 200}, {301, 201},
			{304, 198}, {295, 206}, {290, 1}, {607, 2}, {0, 363}, {9, 354}} {
			h.Point(p[0], p[1])
			run(h, s, 30)
			if s.x != p[0] || s.y != p[1] {
				t.Errorf("mac %v, delay %v: the pointer is on %v,%v and not on %v", s.mac, s.delay, s.x, s.y, p)
			}
			if len(h.queue) > 0 {
				t.Errorf("still busy with %v", p)
			}
		}
	}
}

func TestClicksWait(t *testing.T) {
	s := &system{delay: 2}
	h := New(s)
	h.Frame()
	h.Point(600, 300)
	for range 2 {
		h.Button(true)
		h.Button(false)
	}
	run(h, s, 60)
	if len(s.buttons) != 4 {
		t.Fatalf("the button went %v", s.buttons)
	}
	for i, b := range s.buttons {
		if b.x != 600 || b.y != 300 {
			t.Errorf("the button %v on %v,%v", i, b.x, b.y)
		}
		if i > 0 && b.frame-s.buttons[i-1].frame < pressFrames {
			t.Errorf("the button changed after %v frames", b.frame-s.buttons[i-1].frame)
		}
	}
}

func TestDragFollowsTheLastPlace(t *testing.T) {
	s := &system{delay: 1}
	h := New(s)
	h.Frame()
	h.Point(100, 100)
	h.Button(true)
	for x := range 200 {
		h.Point(100+x, 100+x)
		run(h, s, 1)
	}
	h.Button(false)
	run(h, s, 30)
	last := s.buttons[len(s.buttons)-1]
	if last.down || last.x != 299 || last.y != 299 {
		t.Errorf("let go with %v", last)
	}
}

func TestNoPointer(t *testing.T) {
	s := &system{delay: 1, hidden: true}
	h := New(s)
	if h.Points() {
		t.Error("there is a pointer before the first frame")
	}
	h.Point(100, 100)
	h.Button(true)
	h.Button(false)
	run(h, s, 10)
	if len(s.buttons) != 2 || len(h.queue) > 0 {
		t.Errorf("the button went %v, with %v waiting", s.buttons, h.queue)
	}
	h.Push(4, 2)
	run(h, s, 2)
	if s.x != 4 || s.y != 2 {
		t.Errorf("pushed to %v,%v", s.x, s.y)
	}

	s.hidden = false
	run(h, s, 1)
	if !h.Points() {
		t.Error("there is no pointer once it is seen")
	}
}

func TestLetGo(t *testing.T) {
	s := &system{delay: 1}
	h := New(s)
	h.Button(true)
	run(h, s, 5)
	h.Point(500, 300)
	h.LetGo()
	run(h, s, 5)
	if last := s.buttons[len(s.buttons)-1]; last.down || s.x != 0 {
		t.Errorf("let go with %v, on %v,%v", last, s.x, s.y)
	}
}
