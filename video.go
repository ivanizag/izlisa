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
*/

const (
	ScreenWidth  = 720
	ScreenHeight = 364

	bytesPerLine  = ScreenWidth / 8
	videoPageSize = 0x8000
	videoPageMask = 0x3f
)

// Screen returns what is on the screen now
func (l *Lisa) Screen() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, ScreenWidth, ScreenHeight))
	base := uint32(l.mm.videoLatch&videoPageMask) * videoPageSize
	for y := 0; y < ScreenHeight; y++ {
		for xb := 0; xb < bytesPerLine; xb++ {
			b := l.mm.ram[base+uint32(y*bytesPerLine+xb)]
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
	row, x := l.line, int(l.lineCycles)*4
	if l.lineCycles >= hsyncEnd {
		row, x = (row+1)%linesPerFrame, 0
	} else if l.lineCycles >= visibleCycles {
		x = ScreenWidth - 1
	}
	if row >= ScreenHeight {
		return false
	}
	base := uint32(l.mm.videoLatch&videoPageMask) * videoPageSize
	b := l.mm.ram[base+uint32(row*bytesPerLine+x/8)]
	return b&(0x80>>(x%8)) != 0
}

// DrawScreen writes the screen as RGBA pixels, 4 bytes each, into pix
func (l *Lisa) DrawScreen(pix []uint8) {
	base := uint32(l.mm.videoLatch&videoPageMask) * videoPageSize
	screen := l.mm.ram[base : base+ScreenHeight*bytesPerLine]
	i := 0
	for _, b := range screen {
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
