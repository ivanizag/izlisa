package activities

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ivanizag/izlisa"
)

/*
lisaInfoScreenshots is what lisainfo tells of a disk as things change on it: a
ProFile with LisaWrite, renamed, a letter written and put in a new folder, and
the folder thrown away. What lisainfo -list says at each point goes in
build/activities/lisainfo, for the page.
*/
func lisaInfoScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisainfo"))
	kept := filepath.Join(buildFolder, "activities", "lisainfo")
	must(t, os.MkdirAll(kept, 0o755))
	info := func(path, name string, wants ...string) {
		t.Helper()
		p, err := izlisa.ReadPramInfo(path)
		must(t, err)
		var out strings.Builder
		p.Describe(&out)
		p.List(&out)
		must(t, os.WriteFile(filepath.Join(kept, name+".txt"), []byte(out.String()), 0o644))
		for _, want := range wants {
			if !strings.Contains(out.String(), want) {
				t.Errorf("%v: no %q in:\n%v", name, want, out.String())
			}
		}
	}
	info(officeDiskette(t, lisaCalc), "lisacalc", `On the Desktop it is "LisaCalc – 3.0"`)

	profile := installedProfile(t)
	l, o := startOffice(t, profile)
	installTool(t, o, toolLisaWrite, nil)

	// The disk renamed, and opened
	must(t, o.ClickAt(diskIcon.x, diskIcon.y))
	o.Run(300)
	must(t, o.TypeString("Work\n"))
	o.Run(300)
	must(t, album.Screenshot(l, "renamed"))
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)

	// A folder torn off its pad, and a letter off its own
	must(t, o.ClickAt(322, 72))
	o.Run(300)
	must(t, o.ChooseFromMenu(100, 128))
	o.Run(900)
	must(t, o.TypeString("Letters\n"))
	o.Run(300)
	must(t, o.DoubleClickAt(70, 60))
	o.Run(3000)
	must(t, o.TypeString("To Apple\n"))
	o.Run(300)
	must(t, album.Screenshot(l, "named"))

	// The letter written, put away and put in the folder
	must(t, o.DoubleClickAt(34, 52))
	o.Run(6000)
	must(t, o.TypeString("Dear Sirs,\n\nWhat is on my disk?\n"))
	o.Run(300)
	must(t, album.Screenshot(l, "letter"))
	must(t, o.ChooseFromMenu(100, 68))
	o.Run(3000)
	must(t, o.Drag(34, 52, 264, 52))
	o.Run(3000)
	must(t, o.DoubleClickAt(264, 52))
	o.Run(1500)
	must(t, album.Screenshot(l, "folder"))
	switchOff(t, o)
	info(profile, "folder", `On the Desktop it is "Work"`,
		"\n      Letters ", "\n        To Apple ")

	// The folder thrown away
	l, o = startOffice(t, profile)
	must(t, o.ChooseFromMenu(100, 22))
	o.Run(1200)
	must(t, album.Screenshot(l, "set-aside"))
	must(t, o.Drag(180, 337, 422, 340))
	o.Run(3000)
	must(t, o.DoubleClickAt(422, 340))
	o.Run(1500)
	must(t, album.Screenshot(l, "wastebasket"))
	switchOff(t, o)
	info(profile, "wastebasket", "wastebasket\n      Letters ", "\n        To Apple ")
}
