package activities

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/image/draw"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

/*
printingScreenshots is printing a letter: an ImageWriter connected to the
serial port B in Preferences, a letter written in LisaWrite, the printer
chosen in Format for Printer, and the page as it comes out of the ImageWriter,
which izlisa writes as a PNG file
*/
func printingScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "printing"))
	pages := filepath.Join(t.TempDir(), "page")
	config := testConfig(t)
	config.Profile = toolsProfile(t)
	config.SerialB = "imagewriter:" + pages
	l, o := startOfficeWith(t, config)

	// Preferences: an Imagewriter on the serial port B
	must(t, o.DoubleClickAt(300, 337))
	o.Run(6000)
	dismissSlotNotes(t, o)
	must(t, o.ClickAt(20, 70))
	o.Run(3000)
	must(t, o.ClickAt(22, 104))
	o.Run(3000)
	must(t, album.Screenshot(l, "serial-b"))
	must(t, o.ClickAt(307, 197))
	o.Run(3000)
	must(t, album.Screenshot(l, "connected"))
	must(t, o.ChooseFromMenu(100, 23))
	o.Run(3000)

	// A letter
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, o.DoubleClickAt(70, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(34, 52))
	o.Run(6000)
	must(t, o.TypeString("A Letter from the Lisa\n\n"+
		"Dear Reader,\n\n"+
		"This letter was written in LisaWrite and printed on an ImageWriter, "+
		"dot by dot, the way the Lisa prints everything: the page is drawn "+
		"as it is on the screen and sent to the printer as graphics.\n\n"+
		"Yours sincerely,\n"))
	o.Run(300)

	// The heading, bold and larger
	must(t, o.MoveTo(27, 39))
	o.Run(5)
	o.Hold()
	must(t, o.MoveTo(300, 39))
	o.Run(60)
	o.Release()
	o.Run(120)
	must(t, o.ChooseFromMenu(241, 53))
	o.Run(600)
	must(t, o.ChooseFromMenu(241, 263))
	o.Run(600)
	must(t, o.ClickAt(300, 200))
	o.Run(300)
	must(t, album.Screenshot(l, "letter"))

	// The printer
	must(t, o.OpenMenu(100))
	must(t, album.Screenshot(l, "file-print"))
	must(t, o.CloseMenu())
	o.Run(60)
	must(t, o.ChooseFromMenu(100, 143))
	o.Run(3000)
	must(t, album.Screenshot(l, "format"))
	must(t, o.ClickAt(640, 245))
	o.Run(3000)

	// Printed
	must(t, o.ChooseFromMenu(100, 128))
	o.Run(300)
	must(t, o.ChooseFromMenu(100, 172))
	o.Run(1200)
	must(t, album.Screenshot(l, "monitor"))
	if !o.WaitUntil(120, func() bool { return fileExists(pages + "_001.png") }) {
		t.Fatal("no page came out of the printer")
	}
	must(t, o.ClickAt(585, 108))
	o.Run(600)
	must(t, album.Screenshot(l, "printed"))
	must(t, writePage(pages+"_001.png", album.Path("page.png")))
}

// startOfficeWith starts a Lisa from a configuration whose ProFile has the
// Office System, and runs it until the desktop is there
func startOfficeWith(t *testing.T, config *izlisa.Configuration) (*izlisa.Lisa, *operator.Operator) {
	t.Helper()
	l := buildTestLisa(t, config)
	op := operator.New(l)
	if !op.WaitUntil(120, func() bool { return showsDesktop(l) }) {
		t.Fatal("the desktop of the Office System did not come")
	}
	op.Run(120)
	return l, op
}

/*
dismissSlotNotes answers the notes Preferences opens with on a ProFile
installed from the Bitsavers diskettes: their Lisa had cards in the slots 2
and 3, which this one has not. A note is the black box of the NOTE on the
left.
*/
func dismissSlotNotes(t *testing.T, o *operator.Operator) {
	t.Helper()
	for range 2 {
		if !showsNote(o.Lisa()) {
			return
		}
		must(t, o.ClickAt(607, 117))
		o.Run(1500)
	}
}

// showsNote tells if a NOTE is on the screen, by its black box
func showsNote(l *izlisa.Lisa) bool {
	screen := l.Screen()
	for _, p := range []point{{82, 75}, {150, 75}, {82, 110}, {150, 110}} {
		if screen.GrayAt(p.x, p.y).Y != 0 {
			return false
		}
	}
	return true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// writePage copies a page of the printer at half its size, 72 dots to the
// inch, which is what fits a page of the documentation
func writePage(from string, to string) error {
	f, err := os.Open(from)
	if err != nil {
		return err
	}
	defer f.Close()
	page, err := png.Decode(f)
	if err != nil {
		return err
	}
	b := page.Bounds()
	half := image.NewGray(image.Rect(0, 0, b.Dx()/2, b.Dy()/2))
	draw.ApproxBiLinear.Scale(half, half.Bounds(), page, b, draw.Src, nil)
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	defer out.Close()
	return png.Encode(out, half)
}
