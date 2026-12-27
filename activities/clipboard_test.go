package activities

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/typist"
	"github.com/ivanizag/izlisa/operator"
)

/*
TestOfficeClipboard copies texts in LisaWrite and reads the Clipboard of the
Office System as they get there: short ones, one after another, and some that
don't fit in the memory the system has for them. Like the screenshots, it runs
only if asked for.
*/
func TestOfficeClipboard(t *testing.T) {
	l, o, _ := startClipboard(t)
	copyTexts(t, l, o, "One, “two” and é\n\tthree", "Another", longText("Long", 250),
		longText("More", 80), longText("Last", 80), "Short again")
}

// TestOfficeClipboardAgain does it after switching the Lisa off and on, with
// what the first time left on the disk
func TestOfficeClipboardAgain(t *testing.T) {
	l, o, profile := startClipboard(t)
	copyTexts(t, l, o, longText("Long", 80), longText("More", 80))
	switchOff(t, o)

	// The Disk is open, as it was left
	l, o = startOffice(t, profile)
	copyTexts(t, l, o, "The second time", longText("Second", 80), longText("Third", 80))
}

// startClipboard is the Office System with LisaWrite and the Disk open
func startClipboard(t *testing.T) (*izlisa.Lisa, *operator.Operator, string) {
	t.Helper()
	if os.Getenv("IZLISA_ACTIVITY_SCREENSHOTS") == "" {
		t.Skip("this runs the Office System")
	}
	t.Parallel()
	profile := installedProfile(t)
	l, o := startOffice(t, profile)
	installTool(t, o, toolLisaWrite, nil)
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	return l, o, profile
}

// longText is a text of some pages of the system's, 512 bytes each
func longText(name string, sentences int) string {
	var b strings.Builder
	for i := 0; i < sentences; i++ {
		fmt.Fprintf(&b, "%s%03d the quick brown fox jumps. ", name, i)
		if i%8 == 7 {
			b.WriteString("\n")
		}
	}
	return b.String()
}

// copyTexts tears off a sheet of LisaWrite, with the window of the Disk open,
// and copies the texts on it, one by one
func copyTexts(t *testing.T, l *izlisa.Lisa, o *operator.Operator, texts ...string) {
	t.Helper()
	must(t, o.DoubleClickAt(70, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(34, 52))
	o.Run(6000)
	noText := func(when string) {
		t.Helper()
		if text, err := l.ClipboardText(); !errors.Is(err, izlisa.ErrNoClipboardText) {
			t.Errorf("%v: %q, %v", when, text, err)
		}
	}
	noText("at the start")

	for i, text := range texts {
		if i > 0 {
			// Back to LisaWrite
			must(t, o.ClickAt(300, 200))
			o.Run(3000)
		}
		// All of it is replaced, also what a document left open has
		must(t, o.PressKeys("Apple", "A"))
		o.Run(300)
		ty, missing := typist.New(l, "us", text)
		if len(missing) > 0 {
			t.Fatalf("not typed: %q", string(missing))
		}
		for ty.Left() > 0 {
			ty.Frame()
			l.RunFrames(1)
		}
		o.Run(600)
		must(t, o.PressKeys("Apple", "A"))
		o.Run(600)
		must(t, o.PressKeys("Apple", "C"))
		o.Run(1800)
		noText("before leaving LisaWrite")

		must(t, o.ClickAt(302, 335))
		var got string
		var err error
		if !o.WaitUntil(120, func() bool {
			got, err = l.ClipboardText()
			return err == nil
		}) {
			t.Fatalf("text %v: %v", i, err)
		}
		if got != text {
			t.Errorf("text %v, as it comes: got %v characters %.60q, want %v %.60q", i, len(got), got, len(text), text)
		}
		o.Run(1200)
		if got, err = l.ClipboardText(); err != nil || got != text {
			t.Errorf("text %v, later: got %v characters %.60q, %v", i, len(got), got, err)
		}
	}
}
