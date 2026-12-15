package activities

import (
	"io"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

// MacWorks XL 3.0 and its system disk, with their SHA-256, from a mirror of
// Bitsavers, which answers where bitsavers.org itself can refuse a program
const (
	macWorksURL       = "https://bitsavers.mirrorservice.org/bits/Apple/Lisa/macworks_xl/"
	macWorksDiskette  = "MacWorksXL_3.0_May1985.dc42"
	macWorksSHA256    = "9634e6a5f681a426708cf03df3f2c47c17c179fbe38d6228dab0d5f62c57f992"
	macWorksSystem    = "MacWorksXL_Sys_Disk.dc42"
	macWorksSysSHA256 = "ae226187107e7f6d66d5d7e1f4e58d8fba71660d82048311c5f2d18802eb8c50"
)

/*
macXLScreenshots is the Macintosh XL: a Lisa 2/10 with the boot ROM 3A and
the screen kit, running MacWorks XL 3.0. It starts from the MacWorks
diskette, then the system disk, puts MacWorks on the hard disk inside with
Hard Disk Install, copies the System Folder there, shuts down and starts up
again from the hard disk, to use the desk accessories.
*/
func macXLScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "macintosh-xl"))
	config := testConfig(t)
	config.Model = izlisa.ModelXL
	config.RomFile = filepath.Join(cacheFolder, izlisa.DefaultRomFile3A)
	must(t, izlisa.DownloadRom3A(config.RomFile, io.Discard))
	config.Widget = filepath.Join(t.TempDir(), "macintosh-xl.dc42")
	macWorks := func() string { return copyOf(t, fetch(t, macWorksURL+macWorksDiskette, macWorksSHA256)) }
	system := func() string { return copyOf(t, fetch(t, macWorksURL+macWorksSystem, macWorksSysSHA256)) }
	config.Diskettes = []string{macWorks()}
	l := buildTestLisa(t, config)
	o := operator.New(l)
	snap := func(name string) { must(t, album.Screenshot(l, name)) }
	feed := func(filename string) { must(t, o.FeedDiskette(60, filename)) }

	// The self-test of the ROM 3A, on the screen of the XL, and the
	// hard disk, blank, that it can not start up from
	o.Run(600)
	snap("self-test")
	o.Run(1900)
	snap("blank-hard-disk")
	must(t, o.Chord("Apple+3"))
	o.Run(300)
	snap("startup-from")
	must(t, o.Chord("Apple+2"))

	// MacWorks, which asks for a Macintosh disk with a System on it
	o.Run(1200)
	snap("macworks")
	feed(system())
	o.Run(2400)
	snap("finder")
	must(t, o.DoubleClickAt(386, 166))
	o.Run(900)
	snap("system-folder")
	must(t, o.ClickAt(28, 223))
	o.Run(300)

	// Hard Disk Install: the hard disk erased and made a Macintosh disk,
	// with MacWorks on it, from its diskette, and the system disk again
	must(t, o.DoubleClickAt(514, 100))
	o.Run(1800)
	snap("erase")
	must(t, o.ClickAt(243, 154))
	o.Run(600)
	snap("initializing")
	o.Run(8400)
	snap("copy-macworks")
	must(t, o.ClickAt(504, 154))
	o.Run(1200)
	snap("insert-macworks")
	feed(macWorks())
	o.Run(1200)
	snap("insert-system")
	feed(system())
	o.Run(1800)
	snap("name")
	must(t, o.TypeString("Macintosh XL"))
	o.Run(60)
	must(t, o.ClickAt(465, 159))
	o.Run(1800)
	snap("installed")
	must(t, o.ClickAt(510, 155))
	o.Run(1800)

	// The System Folder copied to the hard disk, moving the window first
	// out of the way of its icon
	must(t, o.Drag(420, 40, 180, 180))
	o.Run(600)
	must(t, o.Drag(146, 306, 566, 112))
	o.Run(300)
	snap("copying")
	o.Run(3000)
	must(t, o.DoubleClickAt(566, 110))
	o.Run(1200)
	snap("hard-disk")

	// Shut Down switches the XL off, and it starts up again from the hard
	// disk, with the drive empty
	must(t, o.ChooseFromMenu(183, 124))
	if !o.WaitUntil(60, l.IsPoweredOff) {
		t.Fatal("the Macintosh XL does not switch off")
	}
	must(t, l.Flush())
	config.Diskettes = nil
	l = buildTestLisa(t, config)
	o = operator.New(l)
	o.Run(3600)
	snap("from-hard-disk")

	// About the Finder, the first item of the Apple menu; a click closes it
	must(t, o.ChooseFromMenu(16, 29))
	o.Run(600)
	snap("about")
	must(t, o.ClickAt(300, 300))
	o.Run(300)

	// The desk accessories, from the Apple menu
	must(t, o.ChooseFromMenu(16, 109))
	o.Run(600)
	must(t, o.TypeString("\nHello from the Macintosh XL!"))
	o.Run(300)
	snap("note-pad")
	must(t, o.ChooseFromMenu(16, 125))
	o.Run(600)
	must(t, o.TypeString("12*34="))
	o.Run(300)
	snap("calculator")
	must(t, o.ChooseFromMenu(16, 173))
	o.Run(600)
	snap("puzzle")
	must(t, o.ChooseFromMenu(16, 141))
	o.Run(600)
	must(t, o.TypeString("Lisa"))
	o.Run(300)
	snap("key-caps")
}
