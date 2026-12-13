package activities

import (
	"path/filepath"
	"testing"
)

/*
firstStepsScreenshots is the desktop of the Office System: the disk opened,
the Clock and the Calculator, a folder torn off the stationery pad of Empty
Folders and named, everything set aside, and the Lisa switched off and on
again, which brings the desktop back as it was
*/
func firstStepsScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "first-steps"))
	profile := installedProfile(t)
	l, o := startOffice(t, profile)
	must(t, album.Screenshot(l, "desktop"))

	// The disk opened, recorded
	must(t, o.MoveTo(658, 340))
	o.Run(30)
	opening := Record(o)
	opening.Capture(100)
	opening.DoubleClick()
	opening.Run(1200, 6)
	must(t, album.SaveRecording(opening, "open-disk", 300))
	must(t, album.Screenshot(l, "disk"))

	// The Clock, and the Calculator
	must(t, o.DoubleClickAt(189, 72))
	o.Run(3000)
	must(t, album.Screenshot(l, "clock"))
	must(t, o.DoubleClickAt(309, 72))
	o.Run(3000)
	must(t, album.Screenshot(l, "calculator-note"))
	must(t, o.ClickAt(607, 120))
	o.Run(600)
	must(t, o.TypeString("365"))
	must(t, o.PressKeys("Pad*"))
	must(t, o.TypeString("24"))
	must(t, o.PressKeys("PadEnter"))
	o.Run(300)
	must(t, album.Screenshot(l, "calculator"))

	// The pad of Empty Folders, and a folder torn off it
	must(t, o.ClickAt(400, 200))
	o.Run(600)
	must(t, o.ClickAt(66, 72))
	o.Run(300)
	must(t, o.OpenMenu(100))
	must(t, album.Screenshot(l, "file-print"))
	must(t, o.MoveTo(100, 128))
	o.Run(20)
	o.Release()
	o.Run(900)
	must(t, album.Screenshot(l, "torn-off"))
	must(t, o.TypeString("Letters"))
	must(t, o.PressKeys("Return"))
	o.Run(300)
	must(t, album.Screenshot(l, "named"))

	// Everything set aside
	must(t, o.ChooseFromMenu(100, 22))
	o.Run(1200)
	must(t, album.Screenshot(l, "set-aside"))

	// The Calculator opened again, and the Lisa switched off with it open
	must(t, o.DoubleClickAt(180, 337))
	o.Run(3000)
	must(t, album.Screenshot(l, "calculator-again"))
	l.PowerKey()
	o.Run(400)
	must(t, album.Screenshot(l, "switching-off"))
	if !o.WaitUntil(120, l.IsPoweredOff) {
		t.Fatal("the Lisa did not switch off")
	}
	must(t, l.Flush())
	l, _ = startOffice(t, profile)
	must(t, album.Screenshot(l, "on-again"))
}
