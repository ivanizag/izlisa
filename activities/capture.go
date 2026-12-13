package activities

import (
	"errors"
	"image"
	"image/draw"
	"image/gif"
	"io"

	"github.com/ivanizag/izlisa/operator"
)

/*
A Recording is an animated screenshot, for what is worth watching move: a GIF
of the screen in its frame, a picture taken every few frames of the machine.
The screen has two colours and changes in little places at a time, so each
picture after the first is only the part of it that changed, and a picture
that changed nothing makes the one before it last longer, up to LongestStill.

Delays are in hundredths of a second, as a GIF counts them. Browsers slow down
anything shorter than two, so a picture is not worth taking more often than
every two frames of the machine.
*/
type Recording struct {
	op     *operator.Operator
	frames []*image.Paletted
	delays []int
	last   *image.Paletted
}

// LongestStill is the longest a picture stays, in hundredths of a second: a
// wait on the machine with nothing changing is shortened to that
const LongestStill = 300

// Record starts a recording of the machine an operator is at. Nothing is
// taken until Capture or Run.
func Record(op *operator.Operator) *Recording {
	return &Recording{op: op}
}

// Capture takes a picture of the screen, shown for a time in hundredths of a
// second
func (r *Recording) Capture(delay int) {
	picture := Frame(r.op.Lisa().Screen())
	if r.last == nil {
		r.frames, r.delays, r.last = append(r.frames, picture), append(r.delays, delay), picture
		return
	}

	// Only the part that changed, if anything did
	changed := image.Rectangle{}
	bounds := picture.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		row := y * picture.Stride
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if picture.Pix[row+x] != r.last.Pix[row+x] {
				changed = changed.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	r.last = picture
	if changed.Empty() {
		r.delays[len(r.delays)-1] = min(r.delays[len(r.delays)-1]+delay, LongestStill)
		return
	}
	part := image.NewPaletted(changed, Palette())
	draw.Draw(part, changed, picture, changed.Min, draw.Src)
	r.frames, r.delays = append(r.frames, part), append(r.delays, delay)
}

// Run runs the machine for some frames, taking a picture every few of them,
// shown for as long as they took
func (r *Recording) Run(frames int, every int) {
	for done := 0; done < frames; done += every {
		r.op.Run(every)
		r.Capture(every * 100 / 60)
	}
}

// glideStep is how far the pointer goes between two pictures of a glide
const glideStep = 12

/*
Glide takes the pointer to a place a little at a time, as a hand would, with a
picture at each step: in a recording the pointer is seen going there, where
the operator's MoveTo would take it there between two pictures.
*/
func (r *Recording) Glide(toX int, toY int) error {
	fromX, fromY := r.op.Pointer()
	distance := max(abs(toX-fromX), abs(toY-fromY))
	steps := distance/glideStep + 1
	for step := 1; step <= steps; step++ {
		if err := r.op.MoveTo(fromX+(toX-fromX)*step/steps, fromY+(toY-fromY)*step/steps); err != nil {
			return err
		}
		r.Capture(3)
	}
	return nil
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// Press presses the button, or lets go of it, and takes a picture after
func (r *Recording) Press(down bool) {
	if down {
		r.op.Hold()
	} else {
		r.op.Release()
	}
	r.Capture(10 * 100 / 60)
}

// DoubleClick clicks twice in a row where the pointer is, with pictures
func (r *Recording) DoubleClick() {
	r.op.DoubleClickAt(r.op.Pointer())
	r.Capture(30 * 100 / 60)
}

/*
Encode writes the recording as a GIF that plays in a loop, the last picture
held for longer, by hold hundredths of a second, so that what it ends on is
seen before it starts again
*/
func (r *Recording) Encode(w io.Writer, hold int) error {
	if len(r.delays) == 0 {
		return errors.New("the recording has nothing in it")
	}
	delays := append([]int(nil), r.delays...)
	delays[len(delays)-1] += hold
	return gif.EncodeAll(w, &gif.GIF{Image: r.frames, Delay: delays})
}
