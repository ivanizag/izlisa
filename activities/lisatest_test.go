package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa/operator"
)

/*
lisaTestScreenshots is LisaTest, the diagnostics diskette of the Lisa 2: its
short test of the whole machine, which ends saying that it works properly, and
the service level, where one board is checked at a time
*/
func lisaTestScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisatest"))
	config := testConfig(t)
	config.Diskettes = []string{lisaTest(t)}
	l := buildTestLisa(t, config)
	o := operator.New(l)

	// The boot menu, and the diskette
	o.Run(1500)
	must(t, album.Screenshot(l, "boot-menu"))
	must(t, o.Chord("Apple+2"))
	o.Run(3000)
	must(t, album.Screenshot(l, "menu"))

	// The short test: the diskette drive tested, the ProFile not, as
	// there is none
	must(t, o.ClickAt(576, 180))
	o.Run(600)
	must(t, album.Screenshot(l, "drive-question"))
	must(t, o.ClickAt(576, 66))
	o.Run(3000)
	must(t, album.Screenshot(l, "profile-question"))
	must(t, o.ClickAt(568, 180))
	o.Run(600)
	must(t, album.Screenshot(l, "testing"))
	o.Run(6000)
	must(t, album.Screenshot(l, "memory"))
	o.Run(60000)
	must(t, album.Screenshot(l, "passed"))

	// The service level, again from the start: one board at a time
	l = buildTestLisa(t, config)
	o = operator.New(l)
	o.Run(1500)
	must(t, o.Chord("Apple+2"))
	o.Run(3000)
	must(t, o.Chord("Apple+Shift+S"))
	o.Run(600)
	must(t, o.OpenMenu(40))
	must(t, album.Screenshot(l, "options"))
	must(t, o.CloseMenu())
	o.Run(60)
	must(t, o.Chord("Apple+C"))
	o.Run(600)
	must(t, album.Screenshot(l, "check"))
	must(t, o.Chord("Apple+6"))
	o.Run(120)
	must(t, album.Screenshot(l, "io-board"))
	must(t, o.ClickAt(622, 270))
	o.Run(1200)
	must(t, album.Screenshot(l, "io-testing"))
	o.Run(6000)
	must(t, album.Screenshot(l, "io-passed"))
}
