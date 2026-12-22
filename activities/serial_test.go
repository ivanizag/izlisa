package activities

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

/*
serialScreenshots is the copy protection of the Office System: LisaCalc
installed on a Lisa with the serial number 00424242, the first copy asking
first, and the same ProFile on two Lisas, the default 12345678, which won't
open LisaCalc, and 00424242 again, which does. The ProFile and the diskette
are kept in build/activities/serial, for praminfo.
*/
func serialScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "serial"))
	profile := installedProfile(t)
	diskette := officeDiskette(t, toolLisaCalc.diskette)
	kept := filepath.Join(buildFolder, "activities", "serial")
	must(t, os.MkdirAll(kept, 0o755))
	keep := func(path, name string) {
		data, err := os.ReadFile(path)
		must(t, err)
		must(t, os.WriteFile(filepath.Join(kept, name), data, 0o644))
	}
	keep(diskette, "lisacalc-before.dc42")

	// The Lisa 00424242 installs LisaCalc
	_, o := startSerial(t, profile, "00424242")
	installToolFrom(t, o, toolLisaCalc, diskette, album)
	switchOff(t, o)
	keep(diskette, "lisacalc-after.dc42")
	keep(profile, "profile.dc42")

	// Another Lisa, 12345678, tears off a sheet and can't open it
	l, o := startSerial(t, profile, "")
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, album.Screenshot(l, "disk"))
	must(t, o.DoubleClickAt(serialPad.x, serialPad.y))
	o.Run(3000)
	must(t, album.Screenshot(l, "torn"))
	must(t, o.DoubleClickAt(serialSheet.x, serialSheet.y))
	o.Run(9000)
	must(t, album.Screenshot(l, "not-licensed"))
	must(t, o.ClickAt(607, 70))
	o.Run(1500)
	switchOff(t, o)

	// The Lisa 00424242 again: the same sheet opens
	l, o = startSerial(t, profile, "00424242")
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, o.DoubleClickAt(serialSheet.x, serialSheet.y))
	o.Run(9000)
	must(t, album.Screenshot(l, "licensed"))
}

// Where LisaCalc Paper is in the Disk, and the sheet torn off it
var (
	serialPad   = point{70, 60}
	serialSheet = point{35, 56}
)

func startSerial(t *testing.T, profile, serial string) (*izlisa.Lisa, *operator.Operator) {
	t.Helper()
	config := testConfig(t)
	config.Profile = profile
	config.Serial = serial
	return startOfficeWith(t, config)
}
