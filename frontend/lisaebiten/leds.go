package main

import (
	"image/color"

	"github.com/ivanizag/izlisa"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

/*
The lights of the disks in use, on the bottom left of the screen: green for the
floppy and, on its right, red for the hard disks.

They are of the window, not of the Lisa: they are drawn over its screen, and
are not in the screens saved. As they cover some of it, there is nothing there
when a disk is idle.
*/

const (
	// ledHold is how many updates, 60 a second, a light stays on after an
	// access: a block takes a millisecond or so, too short to be seen
	ledHold = 6

	// The size and place of the lights, in the pixels of the layout
	ledRadius  = 6
	ledOutline = 2
	ledMargin  = 14
	ledGap     = 6
)

var (
	ledFloppyColor   = color.RGBA{0x20, 0xd0, 0x40, 0xff}
	ledHardDiskColor = color.RGBA{0xf0, 0x28, 0x20, 0xff}
	ledOutlineColor  = color.RGBA{0x20, 0x20, 0x20, 0xff}
)

// diskLed is the light of a disk, or of several
type diskLed struct {
	accesses func() uint64
	color    color.Color

	last uint64
	hold int
}

type diskLeds struct {
	shown bool
	// bottom is the bottom of the screen of the Lisa
	bottom int
	leds   []diskLed
}

func newDiskLeds(l *izlisa.Lisa, bottom int, shown bool) *diskLeds {
	return &diskLeds{
		shown:  shown,
		bottom: bottom,
		leds: []diskLed{
			{accesses: l.FloppyAccesses, color: ledFloppyColor},
			{accesses: l.HardDiskAccesses, color: ledHardDiskColor},
		},
	}
}

// update lights the disks accessed since the last one
func (d *diskLeds) update() {
	for i := range d.leds {
		d.leds[i].update()
	}
}

// update looks for a count that grows. It goes down when a diskette is
// ejected, as each has its own, and that is no access.
func (led *diskLed) update() {
	n := led.accesses()
	if n > led.last {
		led.hold = ledHold
	} else if led.hold > 0 {
		led.hold--
	}
	led.last = n
}

func (d *diskLeds) draw(dst *ebiten.Image) {
	if !d.shown {
		return
	}
	const outer = ledRadius + ledOutline
	y := float32(d.bottom - ledMargin - outer)
	for i, led := range d.leds {
		if led.hold == 0 {
			continue
		}
		x := float32(ledMargin + outer + i*(2*outer+ledGap))
		vector.FillCircle(dst, x, y, outer, ledOutlineColor, true)
		vector.FillCircle(dst, x, y, ledRadius, led.color, true)
	}
}
