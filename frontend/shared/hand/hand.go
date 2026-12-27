/*
Package hand takes the pointer of the Lisa to places, for a frontend where one
points at the screen, as with a finger, and has no mouse to push.

The Lisa takes only movements, and its systems stretch them: LIBHW moves 5
lines for 8 counts down when they are slow and makes them longer when they are
fast, and the Macintosh doubles them. So the hand looks where the pointer has
got to, moves what is left, and looks again, a few times until it is there.

What it is told waits in a queue, as it takes some frames: the button doesn't
go down until the pointer has arrived, stays down long enough to be seen, and
is up long enough between two clicks.
*/
package hand

// Mouse is what the hand is on, the Lisa
type Mouse interface {
	Pointer() (x int, y int, ok bool)
	MouseMove(dx int, dy int)
	MouseButton(down bool)
	SquarePixels() bool
}

// The times, in frames
const (
	// moveFrames is the most to wait for a movement to show: the mouse is
	// reported each 28ms at the slowest
	moveFrames = 4

	// settleFrames is from the pointer arriving to the button going down
	settleFrames = 2

	// pressFrames is the least the button is down, and up
	pressFrames = 3

	// patienceFrames is how long a place is tried for, as a system may keep
	// the pointer from it or not look at the mouse
	patienceFrames = 45

	// blindFrames is how long a system that doesn't tell where its pointer
	// is can go on so before there is taken to be none
	blindFrames = 90
)

const (
	// slowCounts is the most counts across and down in a movement that LIBHW
	// doesn't make longer, and macSlowCounts the Macintosh
	slowCounts    = 8
	macSlowCounts = 4

	// maxCounts is the most in a report of the mouse
	maxCounts = 127
)

type actionKind int

const (
	point actionKind = iota
	push
	button
)

type action struct {
	kind actionKind
	x, y int
	down bool
}

// Hand is on the mouse of a Lisa. Its methods are not to be called at once.
type Hand struct {
	mouse Mouse
	queue []action

	// moved is where the pointer was at the last movement, which has not
	// shown yet for waiting frames more
	movedX, movedY int
	waiting        int

	// tried is the frames spent on the place at the head of the queue
	tried int

	// sinceMove and sinceButton are the frames since the last of each
	sinceMove, sinceButton int
	isDown                 bool

	// blind is the frames since the pointer was last told
	blind int

	// restY is what is left of pushes smaller than a count, in thirds
	restY int
}

// New is a hand on the mouse of a Lisa
func New(mouse Mouse) *Hand {
	return &Hand{mouse: mouse, sinceMove: settleFrames, sinceButton: pressFrames, blind: blindFrames}
}

// Points tells if the pointer can be taken to a place, or only pushed
func (h *Hand) Points() bool {
	return h.blind < blindFrames
}

// Point takes the pointer to a pixel of the screen. Of the places told one
// after another only the last matters.
func (h *Hand) Point(x int, y int) {
	next := action{kind: point, x: x, y: y}
	if last := len(h.queue) - 1; last >= 0 && h.queue[last].kind == point {
		if h.queue[last] != next {
			h.queue[last] = next
			if last == 0 {
				h.tried = 0
			}
		}
		return
	}
	h.queue = append(h.queue, next)
}

// Push moves the pointer by some pixels, wherever it is
func (h *Hand) Push(dx int, dy int) {
	h.queue = append(h.queue, action{kind: push, x: dx, y: dy})
}

// Button presses the button, or lets it go
func (h *Hand) Button(down bool) {
	h.queue = append(h.queue, action{kind: button, down: down})
}

// LetGo forgets what is waiting and lets go of the button
func (h *Hand) LetGo() {
	h.queue = nil
	h.tried, h.waiting = 0, 0
	if h.isDown {
		h.press(false)
	}
}

// Frame does what is due before a frame of the Lisa
func (h *Hand) Frame() {
	x, y, ok := h.mouse.Pointer()
	if ok {
		h.blind = 0
	} else if h.blind < blindFrames {
		h.blind++
	}
	h.sinceMove++
	h.sinceButton++
	if h.waiting > 0 {
		h.waiting--
		if ok && (x != h.movedX || y != h.movedY) {
			h.waiting = 0
		}
	}

	for len(h.queue) > 0 && h.do(h.queue[0], x, y, ok) {
		h.queue = h.queue[1:]
		h.tried = 0
	}
}

// do carries out an action, or a part of it, and tells if it is done
func (h *Hand) do(a action, x int, y int, ok bool) bool {
	switch a.kind {
	case button:
		if h.sinceButton < pressFrames || h.sinceMove < settleFrames {
			return false
		}
		h.press(a.down)
	case push:
		h.push(a.x, a.y)
	case point:
		h.tried++
		if !h.Points() || h.tried > patienceFrames || ok && x == a.x && y == a.y {
			return true
		}
		if ok && h.waiting == 0 {
			dx, dy := lisaCounts(a.x-x, a.y-y)
			if h.mouse.SquarePixels() {
				dx, dy = macCounts(a.x-x, a.y-y)
			}
			h.move(dx, dy)
			h.movedX, h.movedY, h.waiting = x, y, moveFrames
		}
		return false
	}
	return true
}

func (h *Hand) press(down bool) {
	h.mouse.MouseButton(down)
	h.isDown = down
	h.sinceButton = 0
}

func (h *Hand) move(dx int, dy int) {
	h.mouse.MouseMove(dx, dy)
	h.sinceMove = 0
}

// push moves pixels at the pace of the slow movements: a count across, and
// down a count and a half on the pixels of the Lisa
func (h *Hand) push(dx int, dy int) {
	if !h.mouse.SquarePixels() {
		h.restY += dy * 3
		dy = h.restY / 2
		h.restY -= dy * 2
	}
	h.move(dx, dy)
}

// lisaCounts is a movement of the mouse that takes the pointer nearer to a
// place some pixels away, and never past it, on LIBHW
func lisaCounts(x int, y int) (int, int) {
	// Fast, 3 pixels for 2 counts across and one for one down
	dx, dy := x*2/3, y
	if abs(dx)+abs(dy) > slowCounts {
		return clamp(dx, maxCounts), clamp(dy, maxCounts)
	}
	// Slow, one for one across and 5 for 8 down, rounded
	dy = min((8*abs(y)-1)/5, slowCounts)
	if y == 0 {
		dy = 0
	}
	dx = clamp(x, slowCounts-dy)
	if y < 0 {
		dy = -dy
	}
	return dx, dy
}

// macCounts is lisaCounts on the Macintosh, that doubles the fast ones
func macCounts(x int, y int) (int, int) {
	if abs(x)+abs(y) <= macSlowCounts {
		return x, y
	}
	return clamp(x/2, maxCounts), clamp(y/2, maxCounts)
}

func clamp(n int, most int) int {
	return max(-most, min(most, n))
}

func abs(n int) int {
	return max(n, -n)
}
