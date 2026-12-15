package izlisa

import (
	"image"
	"image/color"
)

/*
The screen of the Lisa is 720 by 364 pixels, one bit each, 90 bytes a line:
32760 bytes, read from the 32Kb page of the physical space the video latch
points to. A set bit is black. The pixels are not square, they are taller
than wide, about 2 to 3; a frontend should stretch the image, not this.

The screen kit of the Macintosh XL changes the video state PROM, 341-0229-A
for 341-0348-A, and the CRT's deflection: 608 by 431 square pixels, 76 bytes
a line, 32756 bytes. Both PROMs are on Bitsavers. Each address is a word
time of a line, 4 CPU cycles, with the video address bits 15 and 9; the bit 0
of the data ends the line, bit 2 fetches a word to show, bit 4 low is the
horizontal sync, bit 1 low the vertical one, bit 3 ends the frame. A line of
the Lisa is 56 word times, 45 shown, the sync in the 46th to 50th; of the XL
48, 38 shown, the sync in the 39th to 42nd. The PROM ends the frame at 371
lines on the Lisa, 364 shown, and at 437 on the XL, 431 shown; but LisaTest
counts 379 on the Lisa, and the Hardware Manual (4.5.3) gives its retrace as
15 lines: 8 more than the PROM's. The XL gets the same 8 more, 445.
*/

const (
	videoPageSize = 0x8000
	videoPageMask = 0x3f
)

// videoTiming is the screen and the timing of the video of a model
type videoTiming struct {
	width, height int
	bytesPerLine  int

	// cyclesPerLine and linesPerFrame make the frame; visibleCycles is
	// the part of the line shown, and the horizontal sync is from
	// hsyncStart to hsyncEnd. The vertical sync is the first vsyncLines
	// lines after the last one shown.
	cyclesPerLine uint64
	linesPerFrame int
	visibleCycles uint64
	hsyncStart    uint64
	hsyncEnd      uint64
	vsyncLines    int
}

var lisaVideo = videoTiming{
	width: 720, height: 364, bytesPerLine: 90,
	cyclesPerLine: 56 * 4, linesPerFrame: 364 + 15,
	visibleCycles: 45 * 4, hsyncStart: 46 * 4, hsyncEnd: 51 * 4,
	// LisaTest wants the vertical sync short, see compositeSync
	vsyncLines: 4,
}

var xlVideo = videoTiming{
	width: 608, height: 431, bytesPerLine: 76,
	cyclesPerLine: 48 * 4, linesPerFrame: 431 + 14,
	visibleCycles: 38 * 4, hsyncStart: 39 * 4, hsyncEnd: 43 * 4,
	vsyncLines: 5,
}

// ScreenSize is the width and height of the screen in pixels
func (l *Lisa) ScreenSize() (int, int) {
	return l.video.width, l.video.height
}

// SquarePixels tells if the pixels are square, the Macintosh XL's; the
// Lisa's are taller than wide, 2 to 3
func (l *Lisa) SquarePixels() bool {
	return l.video == &xlVideo
}

func (l *Lisa) screenMemory() []uint8 {
	base := uint32(l.mm.videoLatch&videoPageMask) * videoPageSize
	return l.mm.ram[base : base+uint32(l.video.height*l.video.bytesPerLine)]
}

// Screen returns what is on the screen now
func (l *Lisa) Screen() *image.Gray {
	v := l.video
	img := image.NewGray(image.Rect(0, 0, v.width, v.height))
	screen := l.screenMemory()
	for y := 0; y < v.height; y++ {
		for xb := 0; xb < v.bytesPerLine; xb++ {
			b := screen[y*v.bytesPerLine+xb]
			for bit := 0; bit < 8; bit++ {
				c := color.Gray{Y: 0xff}
				if b&(0x80>>bit) != 0 {
					c.Y = 0
				}
				img.SetGray(xb*8+bit, y, c)
			}
		}
	}
	return img
}

/*
videoData is the pixel the video circuit is sending, as the status register
shows it. Through the blanking it holds the last pixel of the line until the
horizontal sync, and after the sync it has the first one of the next line:
LisaTest wants the same value from a sync to the next on a screen of lines all
black or all white.
*/
func (l *Lisa) videoData() bool {
	v := l.video
	row, x := l.line, int(l.lineCycles)*4
	if l.lineCycles >= v.hsyncEnd {
		row, x = (row+1)%v.linesPerFrame, 0
	} else if l.lineCycles >= v.visibleCycles {
		x = v.width - 1
	}
	if row >= v.height {
		return false
	}
	b := l.screenMemory()[row*v.bytesPerLine+x/8]
	return b&(0x80>>(x%8)) != 0
}

// DrawScreen writes the screen as RGBA pixels, 4 bytes each, into pix
func (l *Lisa) DrawScreen(pix []uint8) {
	i := 0
	for _, b := range l.screenMemory() {
		for bit := 0; bit < 8; bit++ {
			v := uint8(0xff)
			if b&(0x80>>bit) != 0 {
				v = 0
			}
			pix[i], pix[i+1], pix[i+2], pix[i+3] = v, v, v, 0xff
			i += 4
		}
	}
}
