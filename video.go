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
