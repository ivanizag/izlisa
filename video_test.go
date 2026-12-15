package izlisa

import "testing"

func TestDrawScreenMatchesScreen(t *testing.T) {
	l := testLisa(t)
	l.mm.videoLatch = 0x05
	base := 5 * videoPageSize
	for i := 0; i < l.video.height*l.video.bytesPerLine; i++ {
		l.mm.ram[base+i] = uint8(i * 37)
	}

	gray := l.Screen()
	pix := make([]uint8, l.video.width*l.video.height*4)
	l.DrawScreen(pix)
	for i, y := range gray.Pix {
		if pix[i*4] != y || pix[i*4+1] != y || pix[i*4+2] != y || pix[i*4+3] != 0xff {
			t.Fatalf("pixel %v: gray %v, RGBA % x", i, y, pix[i*4:i*4+4])
		}
	}
}

// The Macintosh XL's screen is 608 by 431, square pixels, 76 bytes a line
func TestXLScreen(t *testing.T) {
	l := testLisaXL(t)
	if w, h := l.ScreenSize(); w != 608 || h != 431 || !l.SquarePixels() {
		t.Fatalf("the XL's screen is %vx%v, square %v", w, h, l.SquarePixels())
	}
	l.mm.videoLatch = 0x02
	// the first pixel of the second line
	l.mm.ram[2*videoPageSize+76] = 0x80
	if l.Screen().GrayAt(0, 1).Y != 0 {
		t.Error("the second line does not start at the byte 76")
	}
	if l2 := testLisa(t); l2.SquarePixels() {
		t.Error("the Lisa's pixels are not square")
	}
}
