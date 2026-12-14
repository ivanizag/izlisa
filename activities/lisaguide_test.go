package activities

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

// The word on the Continue button of LisaGuide, which moves as its window
// changes size from topic to topic
var continueWord = []string{
	".XXXXXX.................XX.....XX.........................",
	"XX......................XX................................",
	"XX.......XXXXX..XX.XXX..XXXXX..XX..XX.XXX..XX...XX..XXXXX.",
	"XX......XX...XX.XXX..XX.XX.....XX..XXX..XX.XX...XX.XX...XX",
	"XX......XX...XX.XX...XX.XX.....XX..XX...XX.XX...XX.XXXXXXX",
	"XX......XX...XX.XX...XX.XX.....XX..XX...XX.XX...XX.XX.....",
	"XX......XX...XX.XX...XX.XX.....XX..XX...XX.XX..XXX.XX.....",
	".XXXXXX..XXXXX..XX...XX..XXXX..XX..XX...XX..XXX.XX..XXXXX.",
}

// The title of the Topics menu, which moves right as LisaGuide adds menus
// before it
var topicsWord = []string{
	"XXXXXXXX..................XX................",
	"...XX.......................................",
	"...XX.....XXXXX..XXXXXX...XX...XXXXX..XXXX..",
	"...XX....XX...XX.XX...XX..XX..XX.....XX.....",
	"...XX....XX...XX.XX...XX..XX..XX......XX....",
	"...XX....XX...XX.XX...XX..XX..XX.......XX...",
	"...XX....XX...XX.XX...XX..XX..XX........XX..",
	"...XX.....XXXXX..XXXXXX...XX...XXXXX.XXXX...",
	".................XX.........................",
	".................XX.........................",
}

// findWord is where a word, as rows of X for black, is on the screen, with
// its top between two lines: its top left corner
func findWord(l *izlisa.Lisa, rows []string, top, bottom int) (int, int, bool) {
	screen := l.Screen()
	width := len(rows[0])
	for y := top; y < bottom && y+len(rows) <= izlisa.ScreenHeight; y++ {
	scan:
		for x := 0; x+width <= izlisa.ScreenWidth; x++ {
			for dy, row := range rows {
				for dx := 0; dx < width && dx < len(row); dx++ {
					black := screen.GrayAt(x+dx, y+dy).Y < 128
					if black != (row[dx] == 'X') {
						continue scan
					}
				}
			}
			return x, y, true
		}
	}
	return 0, 0, false
}

/*
lisaGuideScreenshots is LisaGuide, the diskette that teaches the Lisa: started
with it in the drive, its first topic, Of Mice & Menus, done exercise by
exercise, the first exercise of Starting a Document, the overview of every
other topic and the summaries of all of them, and how to stop it
*/
func lisaGuideScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisaguide"))
	config := testConfig(t)
	config.Profile = installedProfile(t)
	config.Diskettes = []string{copyOf(t, officeDiskette(t, "682-0102-A_LisaGuide_3.0"))}
	l := buildTestLisa(t, config)
	o := operator.New(l)
	snap := func(name string) { must(t, album.Screenshot(l, name)) }
	// pressContinue finds the Continue button, out of the way of the
	// pointer, and presses it
	pressContinue := func() {
		t.Helper()
		must(t, o.MoveTo(710, 200))
		x, y, ok := findWord(l, continueWord, 0, izlisa.ScreenHeight)
		if !ok {
			t.Fatal("no Continue button")
		}
		must(t, o.ClickAt(x+29, y+3))
		o.Run(600)
	}
	// topicsX is where the title of the Topics menu is
	topicsX := func() int {
		t.Helper()
		x, _, ok := findWord(l, topicsWord, 0, 8)
		if !ok {
			t.Fatal("no Topics menu")
		}
		return x + 20
	}
	topics := func(item int) {
		t.Helper()
		must(t, o.ChooseFromMenu(topicsX(), item))
		o.Run(600)
	}
	const (
		topicStarting     = 37
		topicEditing      = 52
		topicFiling       = 67
		topicViewing      = 82
		topicStopping     = 97
		topicMoreEditing  = 127
		topicMoreFiling   = 142
		topicSummaries    = 157
		pageFrames        = 600
		startFrames       = 3600
		welcomeWaitFrames = 1800
	)

	// Started with the diskette in the drive, the Office System starts
	// LisaGuide in place of the desktop
	o.Run(startFrames)
	snap("starting")
	if !o.WaitUntil(welcomeWaitFrames/60, func() bool {
		_, _, ok := findWord(l, continueWord, 0, izlisa.ScreenHeight)
		return ok
	}) {
		t.Fatal("LisaGuide did not start")
	}
	o.Run(120)
	snap("welcome")

	// Of Mice & Menus. The pointer moved into the Continue button
	pressContinue()
	snap("exercise-1")
	must(t, o.MoveTo(660, 150))
	o.Run(60)
	must(t, o.MoveTo(300, 150))
	o.Run(60)
	pressContinue()
	snap("exercise-2")
	for _, p := range []point{{20, 40}, {600, 40}, {600, 330}, {20, 330}} {
		must(t, o.MoveTo(p.x, p.y))
		o.Run(30)
	}
	pressContinue()
	snap("practice-or-demo")
	pressContinue()
	snap("exercise-3")
	must(t, o.ClickAt(400, 230))
	o.Run(60)
	must(t, o.ClickAt(246, 266))
	o.Run(60)
	snap("apple-buttons")
	pressContinue()
	snap("very-good")
	pressContinue()
	snap("exercise-4")
	pressContinue()
	snap("exercise-5")
	must(t, o.OpenMenu(topicsX()))
	o.Run(30)
	snap("topics-menu")
	must(t, o.CloseMenu())
	o.Run(60)
	topics(topicStarting)
	snap("starting-overview")

	// Starting a Document: the Samples diskette opened, selecting its icon
	// and choosing Open from the File/Print menu
	pressContinue()
	snap("starting-exercise-1")
	must(t, o.ClickAt(30, 340))
	o.Run(60)
	must(t, o.OpenMenu(40))
	o.Run(30)
	snap("open-samples")
	must(t, o.CloseMenu())
	o.Run(60)
	must(t, o.ChooseFromMenu(40, 82))
	o.Run(1200)
	snap("samples-open")
	pressContinue()
	snap("starting-exercise-2")

	// The overview of each other topic
	for _, topic := range []struct {
		name string
		item int
	}{
		{"editing", topicEditing},
		{"filing", topicFiling},
		{"viewing", topicViewing},
		{"stopping", topicStopping},
		{"more-editing", topicMoreEditing},
		{"more-filing", topicMoreFiling},
	} {
		topics(topic.item)
		snap("overview-" + topic.name)
	}

	// The summaries, page after page
	topics(topicSummaries)
	snap("summaries")
	for n := 1; n <= 8; n++ {
		pressContinue()
		snap(fmt.Sprintf("summary-%v", n))
	}

	// Stopping: Apple and the period
	must(t, o.Chord("Apple+."))
	o.Run(pageFrames)
	snap("stop")
	o.Run(3000)
	snap("stopped")
}
