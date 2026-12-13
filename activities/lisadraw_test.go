package activities

import (
	"path/filepath"
	"testing"
)

// The tools of the palette of LisaDraw, down its left side
var (
	drawText    = point{19, 69}
	drawLine    = point{19, 117}
	drawBox     = point{19, 140}
	drawRounded = point{19, 163}
	drawOval    = point{19, 188}
)

/*
lisaDrawScreenshots is LisaDraw: a diagram of the Lisa, its mouse and its
ProFile, with boxes, an oval, lines between them and their labels, the oval
filled with a pattern
*/
func lisaDrawScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisadraw"))
	l, o := startOffice(t, toolsProfile(t))

	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, album.Screenshot(l, "disk"))
	must(t, o.DoubleClickAt(430, 104))
	o.Run(3000)
	must(t, o.DoubleClickAt(394, 96))
	o.Run(9000)
	must(t, album.Screenshot(l, "blank"))

	shape := func(tool point, fromX, fromY, toX, toY int) {
		must(t, o.ClickAt(tool.x, tool.y))
		must(t, o.Drag(fromX, fromY, toX, toY))
		o.Run(600)
	}
	label := func(x, y int, text string) {
		must(t, o.ClickAt(drawText.x, drawText.y))
		must(t, o.ClickAt(x, y))
		must(t, o.TypeString(text))
		o.Run(300)
	}

	// The Lisa, and its ProFile below
	shape(drawBox, 80, 60, 220, 120)
	must(t, album.Screenshot(l, "box"))
	shape(drawRounded, 80, 180, 220, 230)
	shape(drawLine, 150, 120, 150, 180)

	// The mouse beside, filled
	shape(drawLine, 220, 90, 380, 90)
	shape(drawOval, 380, 60, 540, 120)
	must(t, o.OpenMenu(525))
	must(t, album.Screenshot(l, "fill"))
	must(t, o.MoveTo(525, 54))
	o.Run(20)
	o.Release()
	o.Run(600)

	label(127, 85, "Lisa")
	label(118, 200, "ProFile")
	label(440, 85, "Mouse")
	must(t, o.ClickAt(400, 250))
	o.Run(600)
	must(t, album.Screenshot(l, "diagram"))
}
