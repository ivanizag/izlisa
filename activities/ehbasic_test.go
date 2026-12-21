package activities

import (
	"path/filepath"
	"strings"
	"testing"
)

// EhBASIC for the Lisa Office System, from the v1.0 release of EhBasicLisa:
// its tool diskette and a ProFile with the Office System 3.1 and EhBASIC
// installed, with their SHA-256
const (
	ehBasicRelease = "https://github.com/ivanizag/EhBasicLisa/releases/download/v1.0/"

	ehBasicDisketteURL    = ehBasicRelease + "EhBASIC.dc42"
	ehBasicDisketteSHA256 = "1c87085e23c819667e1dbf85662ce0881b13b9c6bd0c947e7aaad1b782d087d7"
	ehBasicProfileURL     = ehBasicRelease + "EhBASIC.image"
	ehBasicProfileSHA256  = "406ec8dc06d3b2984090ef6a9bfade9b213e9ffd11fdee2763e05107688601dd"
)

// Where EhBASIC Paper and EhBASIC are, in the window of the Disk of the
// ProFile of the release and in that of the diskette
var (
	ehBasicPaper = point{190, 60}
	ehBasicTool  = point{306, 60}
)

/*
ehBasicScreenshots is EhBASIC, a tool of the Office System: started from the
ProFile of its release, a program of numbers typed and run, a drawing in the
graphics panel, and the drawing saved, forgotten and loaded again. Then the
tool diskette, on the ProFile of the installing activity, with the tool and
its paper dragged to the Disk.
*/
func ehBasicScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "ehbasic"))
	profile := copyOf(t, fetch(t, ehBasicProfileURL, ehBasicProfileSHA256))
	l, o := startOffice(t, profile)

	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1200)
	must(t, album.Screenshot(l, "disk"))
	must(t, o.DoubleClickAt(ehBasicTool.x, ehBasicTool.y))
	o.Run(4000)
	must(t, album.Screenshot(l, "ready"))

	// QuickPort takes the lines as fast as they come, but each is given
	// time to be echoed
	typeLines := func(program string) {
		for _, line := range strings.SplitAfter(program, "\n") {
			must(t, o.TypeString(line))
			o.Run(60)
		}
	}

	typeLines(ehBasicSquares)
	typeLines("RUN\n")
	o.Run(600)
	must(t, album.Screenshot(l, "squares"))

	typeLines("NEW\n")
	typeLines(ehBasicDrawing)
	typeLines("RUN\n")
	o.Run(1500)
	must(t, album.Screenshot(l, "drawing"))

	typeLines("SAVE \"PICTURE\"\n")
	o.Run(1200)
	typeLines("NEW\n")
	typeLines("LIST\n")
	typeLines("LOAD \"PICTURE\"\n")
	o.Run(1200)
	typeLines("LIST 10-30\n")
	o.Run(300)
	must(t, album.Screenshot(l, "loaded"))
	switchOff(t, o)

	// The tool diskette, on a Lisa that has the Office System only
	l, o = startOffice(t, installedProfile(t))
	must(t, l.InsertDiskette(copyOf(t, fetch(t, ehBasicDisketteURL, ehBasicDisketteSHA256))))
	o.Run(1500)
	must(t, o.DoubleClickAt(180, 340))
	o.Run(1500)
	must(t, album.Screenshot(l, "diskette"))
	must(t, o.Drag(ehBasicTool.x, ehBasicTool.y, diskIcon.x, diskIcon.y))
	o.Run(3000)
	must(t, o.Drag(ehBasicPaper.x, ehBasicPaper.y, diskIcon.x, diskIcon.y))
	o.Run(3000)
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, album.Screenshot(l, "installed"))
}

// ehBasicSquares is the first program of the page, numbers only
const ehBasicSquares = `10 PRINT "N","SQUARE","ROOT"
20 FOR N=1 TO 10
30 PRINT N,N*N,SQR(N)
40 NEXT
`

// ehBasicDrawing is the program that draws: lines, circles and a curve
const ehBasicDrawing = `10 FOR I=0 TO 130 STEP 5
20 LINE 10,I,10+I*1.6,130
30 NEXT
40 FOR R=10 TO 60 STEP 10
50 ELLIPSE 310-R,65-R,310+R,65+R
60 NEXT
70 MOVE 400,65
80 FOR X=400 TO 590 STEP 2
90 LINE X,65-55*SIN((X-400)/15)
100 NEXT
`
