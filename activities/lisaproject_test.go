package activities

import (
	"path/filepath"
	"testing"
)

/*
lisaProjectScreenshots is LisaProject: a schedule of two tasks between its
start and its end, each with who does it and in how many days, linked in
order, and then the same project as bars on a calendar
*/
func lisaProjectScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisaproject"))
	l, o := startOffice(t, toolsProfile(t))

	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, o.DoubleClickAt(310, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(274, 52))
	o.Run(9000)
	must(t, album.Screenshot(l, "blank"))

	// The title
	must(t, o.DoubleClickAt(361, 93))
	o.Run(600)
	must(t, o.TypeString("Brochure"))
	o.Run(600)

	// The tasks: a box drawn, then its name, who and how many days
	task := func(x int, name, who, days string) {
		must(t, o.Drag(x, 230, x+90, 282))
		o.Run(1200)
		must(t, o.TypeString(name))
		must(t, o.PressKeys("Tab"))
		must(t, o.TypeString(who))
		must(t, o.PressKeys("Tab"))
		must(t, o.TypeString(days))
		must(t, o.PressKeys("Tab"))
		o.Run(1200)
	}
	task(225, "Design", "Ann", "5")
	must(t, album.Screenshot(l, "task"))
	task(370, "Build", "Bob", "10")

	// Linked in order, centre to centre
	for _, link := range [][2]int{{177, 270}, {270, 415}, {415, 516}} {
		must(t, o.Drag(link[0], 256, link[1], 256))
		o.Run(1200)
	}
	o.Run(1800)
	must(t, album.Screenshot(l, "schedule"))

	// The same as bars on the calendar
	must(t, o.OpenMenu(510))
	must(t, album.Screenshot(l, "chart-menu"))
	must(t, o.MoveTo(510, 53))
	o.Run(20)
	o.Release()
	o.Run(6000)
	must(t, album.Screenshot(l, "tasks"))
}
