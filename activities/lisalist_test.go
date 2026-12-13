package activities

import (
	"path/filepath"
	"testing"
)

/*
lisaListScreenshots is LisaList: a list of early computers with the mouse,
its columns named first, its rows typed in, then shown in order of year
*/
func lisaListScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisalist"))
	l, o := startOffice(t, toolsProfile(t))

	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, o.DoubleClickAt(550, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(514, 52))
	o.Run(9000)
	must(t, album.Screenshot(l, "blank"))

	// The columns
	must(t, o.ClickAt(179, 74))
	o.Run(300)
	for _, title := range []string{"Machine", "Year", "Maker"} {
		must(t, o.TypeString(title))
		must(t, o.PressKeys("Tab"))
	}
	o.Run(600)
	must(t, o.ClickAt(237, 89))
	o.Run(600)
	must(t, o.OpenMenu(416))
	must(t, album.Screenshot(l, "columns"))
	must(t, o.CloseMenu())
	o.Run(300)

	// The rows
	must(t, o.ChooseFromMenu(309, 23))
	o.Run(3000)
	must(t, o.ClickAt(55, 88))
	o.Run(600)
	for _, row := range [][3]string{{"Lisa", "1983", "Apple"},
		{"Alto", "1973", "Xerox"}, {"Star", "1981", "Xerox"},
		{"Macintosh", "1984", "Apple"}, {"Lilith", "1980", "ETH"}} {
		must(t, o.TypeString(row[0]))
		must(t, o.PressKeys("Tab"))
		must(t, o.TypeString(row[1]))
		must(t, o.PressKeys("Tab"))
		must(t, o.TypeString(row[2]+"\n"))
	}
	o.Run(900)
	must(t, album.Screenshot(l, "rows"))

	// In order of year
	must(t, o.ChooseFromMenu(309, 53))
	o.Run(3000)
	must(t, o.ClickAt(237, 113))
	o.Run(300)
	must(t, o.OpenMenu(378))
	must(t, album.Screenshot(l, "row-order"))
	must(t, o.MoveTo(378, 23))
	o.Run(20)
	o.Release()
	o.Run(600)
	must(t, album.Screenshot(l, "sort-order"))
	must(t, o.OpenMenu(309))
	must(t, album.Screenshot(l, "list-menu"))
	must(t, o.MoveTo(309, 68))
	o.Run(20)
	o.Release()
	o.Run(3000)
	must(t, album.Screenshot(l, "in-order"))
}
