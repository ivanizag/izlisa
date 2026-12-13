package activities

import (
	"path/filepath"
	"testing"
)

/*
lisaWriteScreenshots is LisaWrite: installed from its diskette, the first of
the tools, then a letter written on a sheet torn off its stationery pad, its
heading made large, and put away
*/
func lisaWriteScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisawrite"))
	l, o := startOffice(t, installedProfile(t))

	installTool(t, o, toolLisaWrite, album)

	// The Disk, and its LisaWrite Paper
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, album.Screenshot(l, "disk"))
	must(t, o.DoubleClickAt(70, 60))
	o.Run(3000)
	must(t, album.Screenshot(l, "torn-off"))
	must(t, o.DoubleClickAt(34, 52))
	o.Run(6000)
	must(t, album.Screenshot(l, "blank"))

	// The letter
	must(t, o.TypeString("A Letter from the Lisa\n\n"+
		"Dear Sir,\n\n"+
		"I am writing this letter on a Lisa. The words appear on the "+
		"screen as they will be printed, and the mouse picks what to "+
		"change.\n\n"+
		"Yours sincerely,\n"))
	o.Run(300)
	must(t, album.Screenshot(l, "typed"))

	// The heading, bold, larger and centred
	must(t, o.MoveTo(27, 39))
	o.Run(5)
	o.Hold()
	must(t, o.MoveTo(300, 39))
	o.Run(60)
	o.Release()
	o.Run(120)
	must(t, o.OpenMenu(241))
	must(t, album.Screenshot(l, "type-style"))
	must(t, o.MoveTo(241, 53))
	o.Run(20)
	o.Release()
	o.Run(600)
	must(t, o.ChooseFromMenu(241, 263))
	o.Run(600)
	must(t, o.ChooseFromMenu(324, 37))
	o.Run(600)
	must(t, o.ClickAt(300, 200))
	o.Run(300)
	must(t, album.Screenshot(l, "letter"))

	// Saved and put away
	must(t, o.ChooseFromMenu(100, 68))
	o.Run(3000)
	must(t, album.Screenshot(l, "put-away"))
}
