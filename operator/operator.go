/*
Package operator drives a Lisa as a person at it would: the mouse moved,
clicked and dragged, menus pulled down, keys pressed and text typed, and
diskettes put in when the drive is empty. The activities in doc/activities
are made with it, and so is the script of the headless frontend.

The Lisa only gets the mouse's movements, never where the pointer is, so the
operator takes the pointer to the top left corner the first time it moves it,
where it stops, and counts from there. The Office System moves the pointer 2
lines for 3 counts of the mouse down, for the Lisa's tall pixels, and a pixel
for each across; the boot ROM and LisaTest move it the same way. Points are in
the pixels of the screen, 720 by 364.
*/
package operator

import (
	"fmt"
	"strings"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/lisalayout"
)

// An Operator is at a Lisa, driving it
type Operator struct {
	l *izlisa.Lisa

	// The pointer, in counts of the mouse from the top left corner, once
	// it has been taken there
	placed bool
	countX int
	countY int

	// mac is MacWorks on a Macintosh XL, which moves the pointer a pixel
	// for a count both ways, and doubles a move of more than a few counts
	// in a tick
	mac bool
}

// New is an operator at a Lisa
func New(l *izlisa.Lisa) *Operator {
	return &Operator{l: l, mac: l.SquarePixels()}
}

// counts is the mouse counts from the top to a line of the screen: 3 for 2
// lines on the Office System, one a line on the Mac
func (o *Operator) counts(y int) int {
	if o.mac {
		return y
	}
	return y * 3 / 2
}

// Lisa is the machine the operator is at
func (o *Operator) Lisa() *izlisa.Lisa {
	return o.l
}

// Run lets the machine run for some frames, a sixtieth of a second each
func (o *Operator) Run(frames int) {
	o.l.RunFrames(uint64(frames))
}

/*
RunUntilIdle lets the machine run until the disks have been used and then
not read or written for idle frames, or for most frames at the most, and
tells how many it ran: to wait for a long job, a build or a copy, without
guessing how long it takes. A job may compute a while before it reaches a
disk, as the boot ROM's tests do, so the quiet counts from the first use.
*/
func (o *Operator) RunUntilIdle(idle int, most int) int {
	last := o.l.DiskAccesses()
	used := false
	quiet := 0
	ran := 0
	for ran < most && !(used && quiet >= idle) {
		o.l.RunFrames(1)
		ran++
		if n := o.l.DiskAccesses(); n != last {
			last = n
			used = true
			quiet = 0
		} else {
			quiet++
		}
	}
	return ran
}

const (
	// mouseStep is the most the mouse moves in a frame, small to keep clear
	// of the acceleration of the pointer
	mouseStep = 3
	// macMouseStep is the same under MacWorks: the Mac doubles the moves
	// of more than 4 counts across and down in a tick
	macMouseStep = 2
	// clickFrames is how long the button is held for a click, and the wait
	// after it
	clickFrames = 10
)

// move moves the mouse a number of its counts, a few in each frame
func (o *Operator) move(dx int, dy int) {
	step := mouseStep
	if o.mac {
		step = macMouseStep
	}
	for dx != 0 || dy != 0 {
		sx := max(-step, min(step, dx))
		sy := max(-step, min(step, dy))
		o.l.MouseMove(sx, sy)
		o.l.RunFrames(1)
		dx -= sx
		dy -= sy
	}
}

// Pointer is where the operator has put the pointer, in pixels of the screen
func (o *Operator) Pointer() (int, int) {
	if o.mac {
		return o.countX, o.countY
	}
	return o.countX, o.countY * 2 / 3
}

// MoveTo takes the pointer to a point of the screen
func (o *Operator) MoveTo(x int, y int) error {
	width, height := o.l.ScreenSize()
	if x < 0 || x >= width || y < 0 || y >= height {
		return fmt.Errorf("the point %v,%v is off the screen", x, y)
	}
	if !o.placed {
		o.move(-width-40, -o.counts(height)-40)
		o.placed = true
		o.countX, o.countY = 0, 0
	}
	toX, toY := x, o.counts(y)
	o.move(toX-o.countX, toY-o.countY)
	o.countX, o.countY = toX, toY
	return nil
}

// Forget forgets where the pointer is, which the next move finds again in the
// corner: the system puts the pointer back in the middle when it starts
func (o *Operator) Forget() {
	o.placed = false
}

// Hold presses the mouse button and keeps it down
func (o *Operator) Hold() {
	o.l.MouseButton(true)
	o.Run(clickFrames)
}

// Release lets go of the mouse button
func (o *Operator) Release() {
	o.l.MouseButton(false)
	o.Run(clickFrames)
}

// Click clicks where the pointer is
func (o *Operator) Click() {
	o.Hold()
	o.Release()
}

// ClickAt takes the pointer to a point and clicks there
func (o *Operator) ClickAt(x int, y int) error {
	if err := o.MoveTo(x, y); err != nil {
		return err
	}
	o.Run(5)
	o.Click()
	return nil
}

// DoubleClickAt takes the pointer to a point and clicks twice there, quickly
func (o *Operator) DoubleClickAt(x int, y int) error {
	if err := o.MoveTo(x, y); err != nil {
		return err
	}
	o.Run(clickFrames)
	for range 2 {
		o.l.MouseButton(true)
		o.Run(3)
		o.l.MouseButton(false)
		o.Run(3)
	}
	o.Run(clickFrames)
	return nil
}

// Drag presses the button at a point, takes the pointer to another and lets
// go there
func (o *Operator) Drag(fromX int, fromY int, toX int, toY int) error {
	if err := o.MoveTo(fromX, fromY); err != nil {
		return err
	}
	o.Run(5)
	o.Hold()
	if err := o.MoveTo(toX, toY); err != nil {
		return err
	}
	o.Run(clickFrames)
	o.Release()
	return nil
}

// menuBarY is the height of the titles of the menu bar
const menuBarY = 5

/*
ChooseFromMenu pulls down the menu whose title is at x, and chooses the item
at the height y: the button is pressed on the title, the pointer goes down to
the item and the button is let go there
*/
func (o *Operator) ChooseFromMenu(titleX int, itemY int) error {
	if err := o.OpenMenu(titleX); err != nil {
		return err
	}
	if err := o.MoveTo(titleX, itemY); err != nil {
		return err
	}
	o.Run(clickFrames)
	o.Release()
	return nil
}

// OpenMenu pulls down the menu whose title is at x, and keeps it down
func (o *Operator) OpenMenu(titleX int) error {
	if err := o.MoveTo(titleX, menuBarY); err != nil {
		return err
	}
	o.Run(5)
	o.Hold()
	o.Run(50)
	return nil
}

// CloseMenu lets go of a menu held down, off it, choosing nothing
func (o *Operator) CloseMenu() error {
	x, _ := o.Pointer()
	_, height := o.l.ScreenSize()
	if err := o.MoveTo(x, height-20); err != nil {
		return err
	}
	o.Release()
	return nil
}

// keyFrames is how long a key is held, and the wait after it
const keyFrames = 4

func keyCode(name string) (uint8, error) {
	code, ok := lisalayout.Codes[name]
	if !ok {
		return 0, fmt.Errorf("the Lisa has no key %q", name)
	}
	return code, nil
}

/*
PressKeys presses keys together, named as in lisalayout.Codes: the first ones
are held, the last one pressed, and then they are let go in the reverse order.
"Apple", "S" is Apple-S.
*/
func (o *Operator) PressKeys(names ...string) error {
	var codes []uint8
	for _, name := range names {
		code, err := keyCode(name)
		if err != nil {
			return err
		}
		codes = append(codes, code)
	}
	for _, code := range codes {
		o.l.KeyEvent(code, true)
		o.Run(2)
	}
	o.Run(keyFrames)
	for i := len(codes) - 1; i >= 0; i-- {
		o.l.KeyEvent(codes[i], false)
		o.Run(2)
	}
	o.Run(keyFrames)
	return nil
}

// Chord presses keys joined by +, as Apple+Shift+S
func (o *Operator) Chord(keys string) error {
	return o.PressKeys(strings.Split(keys, "+")...)
}

// shifted are the characters typed with Shift, by the key they are on
var shifted = map[rune]string{
	'!': "1", '@': "2", '#': "3", '$': "4", '%': "5", '^': "6", '&': "7",
	'*': "8", '(': "9", ')': "0", '_': "-", '+': "=", '{': "[", '}': "]",
	'|': "\\", ':': ";", '"': "'", '<': ",", '>': ".", '?': "/", '~': "`",
}

// keysFor are the keys that type a character
func keysFor(r rune) ([]string, bool) {
	switch {
	case r == '\n':
		return []string{"Return"}, true
	case r == ' ':
		return []string{"Space"}, true
	case r == '\t':
		return []string{"Tab"}, true
	case r >= 'a' && r <= 'z':
		return []string{strings.ToUpper(string(r))}, true
	case r >= 'A' && r <= 'Z':
		return []string{"Shift", string(r)}, true
	}
	if key, ok := shifted[r]; ok {
		return []string{"Shift", key}, true
	}
	if _, ok := lisalayout.Codes[string(r)]; ok {
		return []string{string(r)}, true
	}
	return nil, false
}

// TypeString types text on the keyboard, a key at a time; a new line is
// Return
func (o *Operator) TypeString(text string) error {
	for _, r := range text {
		keys, ok := keysFor(r)
		if !ok {
			return fmt.Errorf("no key types %q", r)
		}
		if err := o.PressKeys(keys...); err != nil {
			return err
		}
	}
	return nil
}

// WaitUntil runs the machine until something is true, looked at every few
// frames, for at most some seconds; it tells if it came true
func (o *Operator) WaitUntil(seconds int, done func() bool) bool {
	for frames := 0; frames < seconds*60; frames += 10 {
		if done() {
			return true
		}
		o.Run(10)
	}
	return done()
}

// insertDelayFrames is how long after the drive is left empty a diskette goes
// in, as a person would: the Office System misses a diskette put in at once
const insertDelayFrames = 120

/*
FeedDiskette waits, at most some seconds, for the drive to be empty, and then
puts in a diskette, a little after, as a person would
*/
func (o *Operator) FeedDiskette(seconds int, filename string) error {
	if !o.WaitUntil(seconds, func() bool { return !o.l.HasDiskette() }) {
		return fmt.Errorf("the diskette is never ejected for %v", filename)
	}
	o.Run(insertDelayFrames)
	return o.l.InsertDiskette(filename)
}
