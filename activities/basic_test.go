package activities

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

// BASIC-Plus 2.0, its four diskettes with their SHA-256. They come from a
// mirror of Bitsavers, which answers where bitsavers.org itself can refuse a
// program.
const basicURL = "https://bitsavers.mirrorservice.org/bits/Apple/Lisa/basic-plus_2.0/"

var basicDiskettes = []struct{ name, sha string }{
	{"basic_plus_1.dc42", "8606186c3268e95131f351ff16efbc13f88e38a3333cf307e75f13a7f67369ef"},
	{"basic_plus_2.dc42", "29a6e96a911bacf5ed3654e64523abe9879e88bcc7b71c34fe07f3b19c6a4aef"},
	{"basic_plus_3.dc42", "f8d495da659ae43d32f853fac395676bdfdb8a164700bac05fd973e16dbcf315"},
	{"basic_plus_4.dc42", "1a4d378bd255b91c0d2f22cb56dd74f70110cce716eef63bc99a2aa75cbd40f1"},
}

// basicDiskette is a copy, for one machine, of a diskette of BASIC-Plus: the
// installer writes on them
func basicDiskette(t *testing.T, n int) string {
	t.Helper()
	d := basicDiskettes[n-1]
	return copyOf(t, fetch(t, basicURL+d.name, d.sha))
}

/*
basicScreenshots is BASIC-Plus: the Workshop 2.0 it comes with installed on a
blank ProFile from its diskettes, and a program typed in, listed, run and
saved
*/
func basicScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "basic"))
	profile := installBasic(t, album)

	config := testConfig(t)
	config.Profile = profile
	l := buildTestLisa(t, config)
	o := operator.New(l)
	if !o.WaitUntil(240, func() bool { return showsCommandLine(l) }) {
		t.Fatal("the Workshop of BASIC did not start")
	}
	o.Run(300)
	must(t, album.Screenshot(l, "workshop"))

	must(t, o.TypeString("B"))
	o.Run(3000)
	must(t, album.Screenshot(l, "ready"))

	must(t, o.TypeString(basicProgram))
	o.Run(300)
	must(t, album.Screenshot(l, "program"))
	must(t, o.TypeString("RUN\n"))
	o.Run(3000)
	must(t, album.Screenshot(l, "run"))
	must(t, o.TypeString("SAVE \"SQUARES\"\n"))
	o.Run(1500)
	must(t, o.TypeString("BYE\n"))
	o.Run(3000)
	must(t, album.Screenshot(l, "bye"))
}

const basicProgram = `10 PRINT "N","SQUARE","ROOT"
20 FOR N = 1 TO 10
30 PRINT N,N*N,SQR(N)
40 NEXT N
50 END
`

/*
installBasic installs the Workshop of BASIC-Plus on a blank ProFile from its
diskettes 2 to 4, the first one again at the end, and starts it up once.
It takes the pictures of the installation when there is an album, and
returns the ProFile.
*/
func installBasic(t *testing.T, album *Album) string {
	t.Helper()
	config := testConfig(t)
	config.Profile = filepath.Join(t.TempDir(), "profile.dc42")
	first := basicDiskette(t, 1)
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

	// Install, on the ProFile, erased
	must(t, o.ClickAt(600, 216))
	o.Run(1500)
	snap("erase")
	must(t, o.ClickAt(596, 186))
	o.Run(600)
	if !o.WaitUntil(10*60, func() bool { return !l.HasDiskette() }) {
		t.Fatal("the first diskette did not come out")
	}
	o.Run(300)
	snap("insert-2")

	for n := 2; n <= 4; n++ {
		must(t, o.FeedDiskette(30*60, basicDiskette(t, n)))
	}
	o.Run(3000)
	snap("installed")
	must(t, o.ClickAt(605, 117))
	o.Run(600)
	must(t, o.FeedDiskette(30*60, first))
	o.Run(6000)

	// Finished, and started up from the ProFile
	must(t, o.ClickAt(597, 70))
	o.Run(3000)
	must(t, o.ClickAt(600, 118))
	o.Forget()
	if !o.WaitUntil(240, func() bool { return showsCommandLine(l) }) {
		snap("failed")
		t.Fatal("the Workshop of BASIC did not start from the ProFile")
	}
	o.Run(300)
	l.PowerKey()
	o.WaitUntil(120, l.IsPoweredOff)
	must(t, l.Flush())
	if _, err := os.Stat(config.Profile); err != nil {
		t.Fatal(err)
	}
	return config.Profile
}

/*
showsCommandLine tells if the command line of a Workshop is at the top of the
screen: its first characters, "{V2.0}", are black on white where the
installer and the boot ROM show their gray
*/
func showsCommandLine(l *izlisa.Lisa) bool {
	screen := l.Screen()
	black := 0
	for x := 8; x < 56; x++ {
		for y := 20; y < 28; y++ {
			if screen.GrayAt(x, y).Y == 0 {
				black++
			}
		}
	}
	return black > 20 && black < 120 && screen.GrayAt(300, 200).Y != 0 &&
		screen.GrayAt(301, 200).Y != 0 && screen.GrayAt(300, 201).Y != 0
}
