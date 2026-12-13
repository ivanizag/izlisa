package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

/*
twoProfilesScreenshots is a second ProFile, on the lower connector of a 2-port
parallel card in slot 2: initialized when the Office System first finds it,
named, a document moved to it, and both disks back after switching off and on
*/
func twoProfilesScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "two-profiles"))
	config := testConfig(t)
	config.Profile = toolsProfile(t)
	config.Slots[1] = "parallel,lower=profile:" + filepath.Join(t.TempDir(), "archive.dc42")

	// The blank ProFile, found at start
	l, o := startLisa(t, config)
	// It is drawn once while the desktop is still being set up, and again
	// when it takes the mouse
	asking := func() bool { return asksQuestion(l) && whiteRun(l, 590, 200, 20) }
	if !o.WaitUntil(120, asking) {
		t.Fatal("the Office System did not ask about the blank ProFile")
	}
	o.Run(600)
	if !o.WaitUntil(120, asking) {
		t.Fatal("the Office System did not ask again about the blank ProFile")
	}
	o.Run(120)
	must(t, album.Screenshot(l, "not-lisa-format"))
	must(t, o.ClickAt(597, 302))
	o.Run(600)
	must(t, album.Screenshot(l, "initializing"))
	if !o.WaitUntil(600, func() bool { return showsDesktop(l) }) {
		_ = album.Screenshot(l, "stuck")
		t.Fatal("the desktop did not come after initializing")
	}
	o.Run(300)
	must(t, album.Screenshot(l, "new-disk"))

	// Its name
	must(t, o.ClickAt(180, 350))
	o.Run(300)
	must(t, o.TypeString("Archive"))
	must(t, o.ClickAt(400, 200))
	o.Run(600)
	must(t, album.Screenshot(l, "named"))

	// A note, written on the first ProFile
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, o.DoubleClickAt(70, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(34, 52))
	o.Run(6000)
	must(t, o.TypeString("To be kept on the Archive.\n"))
	o.Run(300)
	must(t, o.ChooseFromMenu(100, 68))
	o.Run(3000)
	must(t, album.Screenshot(l, "note"))

	// Moved to the Archive
	must(t, o.Drag(34, 52, 180, 340))
	o.Run(6000)
	must(t, album.Screenshot(l, "moved"))
	must(t, o.DoubleClickAt(180, 340))
	o.Run(3000)
	must(t, album.Screenshot(l, "archive"))

	// Switched off, and on
	switchOff(t, o)
	l, o = startLisa(t, config)
	if !o.WaitUntil(120, func() bool { return showsDesktop(l) }) {
		t.Fatal("the desktop did not come back")
	}
	o.Run(600)
	must(t, album.Screenshot(l, "again"))
}

// startLisa builds a Lisa from a configuration and its operator, and leaves
// it starting
func startLisa(t *testing.T, config *izlisa.Configuration) (*izlisa.Lisa, *operator.Operator) {
	t.Helper()
	l := buildTestLisa(t, config)
	return l, operator.New(l)
}

// whiteRun tells if a run of pixels of a row is all white, as inside a dialog
// and never on the gray of the desktop
func whiteRun(l *izlisa.Lisa, x int, y int, length int) bool {
	screen := l.Screen()
	for i := range length {
		if screen.GrayAt(x+i, y).Y == 0 {
			return false
		}
	}
	return true
}
