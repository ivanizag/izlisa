package activities

import (
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa/operator"
)

// Lisa Xenix 3.0, the boot diskette and the seven of the operating system,
// with their SHA-256. They come from a mirror of Bitsavers, which answers
// where bitsavers.org itself can refuse a program.
const xenixURL = "https://bitsavers.mirrorservice.org/bits/Apple/Lisa/xenix_3.0_rel1.0/Xenix_3.0_rel_1_%2340067/"

var xenixDiskettes = []struct{ name, sha string }{
	{"boot.dc42", "302241881ec4e64ebfc4d6f23a557cbabd570d672ac095ddb896ca1c538c7fb6"},
	{"disk01.dc42", "4a27a0d731d63c148403d6f42b33cee6d0d953ce5bf2789f753258d2ecc90c57"},
	{"disk02.dc42", "128c74e0f255afbf53b6d762edc6c1ce7c9af2b22f151ce69ce1a07e20ee547e"},
	{"disk03.dc42", "a14c96fc24cfce35e60d6afab2547a9700403a96f58a0635eb141390f4c701c7"},
	{"disk04.dc42", "d0a614c51ca57b239318bf6c3941b86974fe908253cad583facf1375c240139d"},
	{"disk05.dc42", "29384aae23ae0d82651c6e4923b47de113fb1143678d90e7ed721648224fc599"},
	{"disk06.dc42", "7932e53bfdafbd26c780cf4a748ada267c4ab63ab18f4e8e56bffcbff95e3a7e"},
	{"disk07.dc42", "53020eae39ed1b8d586aad357e5b363707f6236f00e482b6a680959ec82003c7"},
}

// xenixDiskette is a copy, for one machine, of a diskette of Xenix: 0 is the
// boot diskette, 1 to 7 the operating system
func xenixDiskette(t *testing.T, n int) string {
	t.Helper()
	d := xenixDiskettes[n]
	return copyOf(t, fetch(t, xenixURL+d.name, d.sha))
}

/*
xenixScreenshots is Lisa Xenix 3.0: started from its boot diskette, a 5Mb
ProFile initialized and the operating system installed on it from seven
diskettes, started up from the ProFile, and then logged in to and used
*/
func xenixScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "xenix"))
	config := testConfig(t)
	config.Profile = filepath.Join(t.TempDir(), "xenix.dc42")
	config.Diskettes = []string{xenixDiskette(t, 0)}
	l := buildTestLisa(t, config)
	o := operator.New(l)
	snap := func(name string) { must(t, album.Screenshot(l, name)) }
	// restart is switching off and on, with the drive empty: the boot ROM
	// starts up from the ProFile, and its boot program asks what to start
	restart := func() {
		must(t, l.Flush())
		config.Diskettes = nil
		l = buildTestLisa(t, config)
		o = operator.New(l)
		o.Run(2400)
	}
	typed := func(text string, frames int) {
		must(t, o.TypeString(text))
		o.Run(frames)
	}
	// The boot program swallows the first key pressed, with the reset
	// report the boot ROM leaves it: Shift, which types nothing, goes first
	shift := func() {
		must(t, o.PressKeys("Shift"))
		o.Run(60)
	}

	// Started up from the diskette, as the ProFile is blank: the boot
	// program, and its kernel
	o.Run(3000)
	must(t, o.Chord("Apple+3"))
	o.Run(300)
	must(t, o.Chord("Apple+2"))
	o.Run(3000)
	snap("boot")
	shift()
	typed("fd(2,0)xenix", 300)
	snap("boot-floppy-kernel")
	typed("\n", 9000)
	snap("boot-floppy")

	// The ProFile initialized
	typed("hdinit\n", 3000)
	typed("y\n", 3000)
	snap("hdinit")
	typed("5\n", 18000)
	snap("hdinit-done")

	// The system installed on it, started from the ProFile: its boot
	// program, from the kernel on it, pf(0,0)xenix
	restart()
	shift()
	typed("pf(0,0)xenix", 300)
	snap("boot-profile")
	typed("\n", 9000)
	snap("installation")
	typed("n\n", 3000)
	typed("y\n", 3000)
	snap("first-floppy")
	for n := 1; n <= 7; n++ {
		must(t, o.FeedDiskette(60, xenixDiskette(t, n)))
		o.Run(600)
		typed("y\n", 600)
		if n == 1 {
			o.Run(1200)
			snap("extracting")
		}
	}
	o.Run(6000)
	typed("n\n", 3000)
	typed("n\n", 3000)
	typed("n\n", 3000)
	snap("installed")

	// Xenix, from the ProFile
	restart()
	shift()
	typed("pf(0,0)xenix\n", 9000)
	snap("control-d")
	must(t, o.Chord("Apple+D"))
	o.Run(3000)
	typed("\n", 9000)
	snap("login")
	typed("root\n", 3000)
	snap("welcome")
	typed("\n", 3000)
	typed("ls /\n", 1200)
	typed("df\n", 1200)
	typed("uname -a\n", 1200)
	snap("commands")
	typed("echo 'Hello from Xenix' > hello\n", 600)
	typed("cat hello\n", 600)
	typed("ls -l\n", 1200)
	snap("files")
	typed("haltsys\n", 3000)
	snap("haltsys")
}
