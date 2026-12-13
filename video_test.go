package izlisa

import "testing"

func TestDrawScreenMatchesScreen(t *testing.T) {
	l := testLisa(t)
	l.mm.videoLatch = 0x05
	base := 5 * videoPageSize
	for i := 0; i < ScreenHeight*bytesPerLine; i++ {
		l.mm.ram[base+i] = uint8(i * 37)
	}

	gray := l.Screen()
	pix := make([]uint8, ScreenWidth*ScreenHeight*4)
	l.DrawScreen(pix)
	for i, y := range gray.Pix {
		if pix[i*4] != y || pix[i*4+1] != y || pix[i*4+2] != y || pix[i*4+3] != 0xff {
			t.Fatalf("pixel %v: gray %v, RGBA % x", i, y, pix[i*4:i*4+4])
		}
	}
}
