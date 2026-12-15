package activities

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

// MacPaint 1.5, a 400K startup diskette of the Macintosh with System 2.0 and
// Finder 4.1 on it, a bare image of its blocks kept at the Internet Archive
const (
	macPaintURL    = "https://archive.org/download/mac_Paint_2/Paint_2.dsk"
	macPaintSHA256 = "735b0f5c557937f7177ef64b94d85b702074ef59d71f67c6a0c95c099d99e483"
)

/*
macPaintScreenshots is the Macintosh XL running a diskette of the Macintosh
as it was sold, MacPaint 1.5, unchanged. MacWorks XL starts from its own
diskette and takes the System from the MacPaint one; MacPaint draws on the
screen of the XL, and saves a document back to the diskette.
*/
func macPaintScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "macpaint"))
	config := testConfig(t)
	config.Model = izlisa.ModelXL
	config.RomFile = filepath.Join(cacheFolder, izlisa.DefaultRomFile3A)
	must(t, izlisa.DownloadRom3A(config.RomFile, io.Discard))
	config.Widget = filepath.Join(t.TempDir(), "macintosh-xl.dc42")
	config.Diskettes = []string{copyOf(t, fetch(t, macWorksURL+macWorksDiskette, macWorksSHA256))}
	paint := copyOf(t, fetch(t, macPaintURL, macPaintSHA256))
	l := buildTestLisa(t, config)
	o := operator.New(l)
	snap := func(name string) { must(t, album.Screenshot(l, name)) }

	// MacWorks from its diskette, as the hard disk is blank, and the
	// MacPaint diskette given to it as the disk with the System
	o.Run(2500)
	must(t, o.Chord("Apple+3"))
	o.Run(300)
	must(t, o.Chord("Apple+2"))
	o.Run(1200)
	snap("macworks")
	must(t, o.FeedDiskette(60, paint))
	o.Run(3000)
	snap("finder")
	must(t, o.DoubleClickAt(568, 42))
	o.Run(1200)
	snap("paint-disk")
	must(t, o.DoubleClickAt(93, 136))
	o.Run(2400)
	snap("macpaint")

	// A rectangle filled with bricks, an oval with another pattern, and a
	// line of text in 24 points
	must(t, o.ClickAt(350, 309))
	must(t, o.ClickAt(55, 149))
	must(t, o.Drag(110, 70, 230, 160))
	o.Run(300)
	snap("bricks")
	must(t, o.ClickAt(430, 309))
	must(t, o.ClickAt(55, 192))
	must(t, o.Drag(260, 80, 400, 170))
	o.Run(300)
	must(t, o.ClickAt(55, 62))
	must(t, o.ChooseFromMenu(255, 107))
	o.Run(200)
	must(t, o.ClickAt(120, 215))
	must(t, o.TypeString("Macintosh XL"))
	o.Run(300)
	snap("drawing")

	// Show Page, the drawing on the whole page, and About MacPaint
	must(t, o.ChooseFromMenu(135, 59))
	o.Run(900)
	snap("show-page")
	must(t, o.ClickAt(439, 228))
	o.Run(600)
	must(t, o.ChooseFromMenu(20, 28))
	o.Run(900)
	snap("about")
	must(t, o.ClickAt(419, 149))
	o.Run(600)

	// Saved on the diskette, and seen from the Finder after quitting
	must(t, o.ChooseFromMenu(53, 91))
	o.Run(900)
	must(t, o.TypeString("XL Drawing"))
	o.Run(300)
	snap("save")
	must(t, o.ClickAt(170, 182))
	o.Run(1800)
	must(t, o.ChooseFromMenu(53, 171))
	o.Run(3000)
	snap("saved")

	must(t, l.Flush())
	data, err := os.ReadFile(paint)
	must(t, err)
	if len(data) != 400*1024 || !bytes.Contains(data, []byte("XL Drawing")) {
		t.Fatal("the drawing is not saved in the .dsk image")
	}
}
