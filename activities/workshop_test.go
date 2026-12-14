package activities

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

// The Lisa Workshop 3.0, the diskettes the installation asks for, with their
// SHA-256. The diskettes 7 to 9 have the rest of the files, for the File
// Manager to copy when they are wanted. They come from a mirror of
// Bitsavers, which answers where bitsavers.org itself can refuse a program.
const (
	bitsaversMirror = "https://bitsavers.mirrorservice.org/bits/Apple/Lisa/"
	workshopURL     = bitsaversMirror + "workshop_3.0/"
)

var workshopDiskettes = []struct{ name, sha string }{
	{"688-0036_Pascal_Workshop_3.0_1.dc42", "e6ed166c82e7c1ab1ed77b31dd01ead7d74afcfada5582e313dd1e0ef6af6128"},
	{"688-0037_Pascal_Workshop_3.0_2.dc42", "6c63ac47e4b6138cd0289dff6ff13f58e110a02082da15a2e67bfab8143352b4"},
	{"688-0038_Pascal_Workshop_3.0_3.dc42", "6cf5ac79f0d9a69bf5d01df79b8c39d3b641dd5cb8094369da665279bfb73d83"},
	{"688-0039_Pascal_Workshop_3.0_4.dc42", "71de642aa0035fa8f4c9376546df6800acfa2e297efebc3ed7d31e3d9db19b77"},
	{"688-0040_Pascal_Workshop_3.0_5.dc42", "f1e01497d8485fe6f637afb19a5605fd64401e0f10adf03af31c30085c6c0019"},
	{"688-0041_Pascal_Workshop_3.0_6.dc42", "f5bd8f18c8e60c9db0088ca1e919b0f9969eaff35a30ae9049a17ef5a2e23544"},
}

// workshopDiskette is a copy, for one machine, of a diskette of the Workshop:
// the installer writes on them
func workshopDiskette(t *testing.T, n int) string {
	t.Helper()
	d := workshopDiskettes[n-1]
	return copyOf(t, fetch(t, workshopURL+d.name, d.sha))
}

/*
workshopScreenshots is the Lisa Workshop: installed from its diskettes on a
blank ProFile, and a Pascal program written in its editor, compiled, linked
and run
*/
func workshopScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "workshop"))
	profile := installWorkshop(t, album)

	l, o := startWorkshop(t, profile)
	must(t, album.Screenshot(l, "workshop"))

	// The editor, and a sheet torn off its stationery
	must(t, o.TypeString("E"))
	o.Run(3000)
	must(t, album.Screenshot(l, "open"))
	must(t, o.TypeString("\n"))
	o.Run(1200)
	must(t, o.ChooseFromMenu(112, 173))
	o.Run(1200)
	must(t, o.TypeString("\n"))
	o.Run(3000)

	// The program
	must(t, o.TypeString(helloProgram))
	o.Run(600)
	must(t, album.Screenshot(l, "program"))
	must(t, o.ChooseFromMenu(112, 23))
	o.Run(1200)
	must(t, o.TypeString("hello"))
	o.Run(60)
	must(t, album.Screenshot(l, "save-as"))
	must(t, o.TypeString("\n"))
	o.Run(3000)
	must(t, o.Chord("Apple+Q"))
	o.Run(3000)

	// Compiled
	must(t, o.TypeString("P"))
	o.Run(1200)
	must(t, o.TypeString("hello\n"))
	o.Run(600)
	must(t, o.TypeString("\n"))
	o.Run(600)
	must(t, album.Screenshot(l, "compiler"))
	must(t, o.TypeString("\n"))
	o.Run(3000)
	must(t, album.Screenshot(l, "compiled"))

	// Linked
	must(t, o.TypeString("L"))
	o.Run(1200)
	must(t, o.TypeString("hello\n"))
	o.Run(600)
	must(t, o.TypeString("iospaslib\n"))
	o.Run(600)
	must(t, o.TypeString("\n"))
	o.Run(600)
	must(t, o.TypeString("\n"))
	o.Run(600)
	must(t, o.TypeString("hello\n"))
	o.Run(3000)
	must(t, album.Screenshot(l, "linked"))

	// Run
	must(t, o.TypeString("R"))
	o.Run(1200)
	must(t, o.TypeString("hello\n"))
	o.Run(1200)
	must(t, album.Screenshot(l, "run"))
}

const helloProgram = `program Hello;
var i: integer;
begin
for i := 1 to 5 do
writeln('Hello from the Lisa ', i);
end.
`

/*
workshopProfile is a copy, for one machine, of a ProFile with the Workshop
installed, made the first time and kept in the cache
*/
func workshopProfile(t *testing.T) string {
	t.Helper()
	kept := filepath.Join(cacheFolder, "profile-workshop.dc42")
	if _, err := os.Stat(kept); err != nil {
		made := installWorkshop(t, nil)
		data, err := os.ReadFile(made)
		must(t, err)
		must(t, os.WriteFile(kept, data, 0o644))
	}
	return copyOf(t, kept)
}

/*
installWorkshop installs the Workshop on a blank ProFile from its diskettes 1
to 6, the first one again at the end, and starts it up once from the
ProFile. It takes the pictures of the installation when there is an album,
and returns the ProFile.
*/
func installWorkshop(t *testing.T, album *Album) string {
	t.Helper()
	config := testConfig(t)
	config.Profile = filepath.Join(t.TempDir(), "profile.dc42")
	first := workshopDiskette(t, 1)
	config.Diskettes = []string{first}
	l := buildTestLisa(t, config)
	o := operator.New(l)
	snap := func(name string) {
		if album != nil {
			must(t, album.Screenshot(l, name))
		}
	}

	// Started up from the diskette
	o.Run(3000)
	must(t, o.Chord("Apple+3"))
	o.Run(300)
	must(t, o.Chord("Apple+2"))
	o.Run(4000)
	snap("installer")

	// Install, on the parallel connector, erased, not shared with MacWorks
	must(t, o.ClickAt(600, 208))
	o.Run(1500)
	must(t, o.ClickAt(607, 121))
	o.Run(3000)
	must(t, o.ClickAt(600, 173))
	o.Run(3000)
	must(t, o.ClickAt(600, 70))
	o.Run(600)
	if !o.WaitUntil(10*60, func() bool { return !l.HasDiskette() }) {
		t.Fatal("the first diskette did not come out")
	}
	o.Run(300)
	snap("insert-2")

	for n := 2; n <= 6; n++ {
		must(t, o.FeedDiskette(30*60, workshopDiskette(t, n)))
	}
	must(t, o.FeedDiskette(30*60, first))
	o.Run(6000)
	snap("installed")

	// Finished, and started up from the ProFile
	must(t, o.ClickAt(607, 118))
	o.Run(3000)
	must(t, o.ClickAt(600, 72))
	o.Run(3000)
	snap("off-or-start-up")
	must(t, o.ClickAt(600, 118))
	o.Forget()
	if !o.WaitUntil(240, func() bool { return showsWorkshop(l) }) {
		snap("failed")
		t.Fatal("the Workshop did not start from the ProFile")
	}
	switchOffWorkshop(t, o)
	return config.Profile
}

// startWorkshop starts a Lisa from a ProFile with the Workshop, and runs it
// until its command line is there
func startWorkshop(t *testing.T, profile string, diskettes ...string) (*izlisa.Lisa, *operator.Operator) {
	t.Helper()
	config := testConfig(t)
	config.Profile = profile
	config.Diskettes = diskettes
	l := buildTestLisa(t, config)
	o := operator.New(l)
	if !o.WaitUntil(240, func() bool { return showsWorkshop(l) }) {
		t.Fatal("the Workshop did not start")
	}
	o.Run(300)
	return l, o
}

/*
showsWorkshop tells if the command line of the Workshop is at the top of the
screen: its first characters, "{V3.0}", are black on a white line where the
desktop of the Office System has its menu bar
*/
func showsWorkshop(l *izlisa.Lisa) bool {
	screen := l.Screen()
	black := 0
	for x := 8; x < 56; x++ {
		for y := 20; y < 28; y++ {
			if screen.GrayAt(x, y).Y == 0 {
				black++
			}
		}
	}
	// The gray of the boot ROM and of the desktop is half black
	return black > 20 && black < 120 && screen.GrayAt(300, 200).Y != 0 &&
		screen.GrayAt(301, 200).Y != 0 && screen.GrayAt(300, 201).Y != 0
}

// switchOffWorkshop switches the Lisa off from the command line of the
// Workshop, and writes its disks back
func switchOffWorkshop(t *testing.T, o *operator.Operator) {
	t.Helper()
	l := o.Lisa()
	l.PowerKey()
	if !o.WaitUntil(120, l.IsPoweredOff) {
		fmt.Println("the Workshop did not switch off; the ProFile is kept as it is")
	}
	must(t, l.Flush())
}
