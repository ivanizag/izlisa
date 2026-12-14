package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa/operator"
)

func installingScreenshots(t *testing.T) {
	installOfficeSystem(t, NewAlbum(filepath.Join(activityImages, "installing")))
}

/*
installOfficeSystem installs the Office System 3.1 from its five diskettes on
a blank 10Mb ProFile, as the installing activity tells: the boot ROM finds
the ProFile blank, the diskette is chosen in its Startup From menu, the
installer erases the ProFile and asks for the diskettes, and the Lisa starts
up from the ProFile. The startup device is checked in Preferences, and the
Lisa switched off. It takes the pictures of the page when there is an album,
and returns the ProFile.
*/
func installOfficeSystem(t *testing.T, album *Album) string {
	t.Helper()
	config := testConfig(t)
	config.Profile = filepath.Join(t.TempDir(), "profile.dc42")
	// The installer marks the first diskette and wants that one back at
	// the end, not another copy
	first := officeDiskette(t, officeSystem1)
	config.Diskettes = []string{first}
	l := buildTestLisa(t, config)
	o := operator.New(l)
	snap := func(name string) {
		if album != nil {
			must(t, album.Screenshot(l, name))
		}
	}

	// The ROM's self test, and then the ProFile, blank: error 84
	o.Run(3000)
	snap("blank-profile")

	// Startup From, and the diskette
	must(t, o.Chord("Apple+3"))
	o.Run(300)
	snap("startup-from")
	must(t, o.Chord("Apple+2"))
	o.Run(4000)
	snap("installer")

	// Install, on the disk of the parallel connector, erased; not shared
	// with MacWorks
	must(t, o.ClickAt(600, 216))
	o.Run(1500)
	snap("parallel-connector")
	must(t, o.ClickAt(607, 121))
	o.Run(1500)
	snap("erase")
	must(t, o.ClickAt(600, 173))
	o.Run(3000)
	snap("macworks")
	must(t, o.ClickAt(600, 70))
	o.Run(600)
	snap("erasing")
	if !o.WaitUntil(10*60, func() bool { return !l.HasDiskette() }) {
		t.Fatal("the first diskette did not come out")
	}
	o.Run(300)
	snap("insert-2")

	// The diskettes, as they are asked for
	for _, diskette := range []string{officeSystem2, officeSystem3, officeSystem4, officeSystem5} {
		must(t, o.FeedDiskette(30*60, officeDiskette(t, diskette)))
	}
	must(t, o.FeedDiskette(30*60, first))
	o.Run(3000)
	snap("installed")
	must(t, o.ClickAt(607, 118))
	o.Run(2000)
	must(t, o.ClickAt(600, 70))
	o.Run(2000)
	snap("off-or-start-up")

	// Started up from the ProFile
	must(t, o.ClickAt(600, 118))
	o.Forget()
	if !o.WaitUntil(240, func() bool { return showsDesktop(l) }) {
		snap("failed")
		t.Fatal("the Office System did not start from the ProFile")
	}
	o.Run(600)
	snap("desktop")

	// Preferences: the notes on the cards of the Lisa the diskettes were
	// made on, and the ProFile of the parallel connector to start up from
	must(t, o.DoubleClickAt(297, 337))
	o.Run(1500)
	snap("slot-2")
	must(t, o.ClickAt(607, 118))
	o.Run(600)
	must(t, o.ClickAt(607, 118))
	o.Run(600)
	must(t, o.ClickAt(326, 49))
	o.Run(900)
	must(t, o.ClickAt(27, 121))
	o.Run(300)
	snap("will-start-up")
	must(t, o.ClickAt(606, 114))
	o.Run(300)
	snap("select-defaults")
	must(t, o.ChooseFromMenu(100, 37)) // File/Print, Set Aside Preferences
	o.Run(600)

	// Off with the power switch
	l.PowerKey()
	if !o.WaitUntil(120, l.IsPoweredOff) {
		t.Fatal("the Lisa did not switch off")
	}
	must(t, l.Flush())
	return config.Profile
}
