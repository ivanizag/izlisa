package activities

import (
	"path/filepath"
	"testing"
)

/*
lisaCalcScreenshots is LisaCalc and LisaGraph: both installed, a budget on a
sheet torn off the LisaCalc pad with its total by a formula, then its figures
copied and pasted into a LisaGraph sheet, which draws them
*/
func lisaCalcScreenshots(t *testing.T) {
	album := NewAlbum(filepath.Join(activityImages, "lisacalc"))
	l, o := startOffice(t, installedProfile(t))

	installTool(t, o, toolLisaCalc, album)
	installTool(t, o, toolLisaGraph, nil)

	// A new sheet
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, album.Screenshot(l, "disk"))
	must(t, o.DoubleClickAt(308, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(272, 52))
	o.Run(9000)
	must(t, album.Screenshot(l, "sheet"))

	// The budget: a label and a figure a row, Tab between them
	must(t, o.ClickAt(67, 84))
	o.Run(300)
	for _, row := range [][2]string{{"Rent", "1200"}, {"Food", "450"},
		{"Travel", "150"}, {"Fun", "200"}} {
		must(t, o.TypeString(row[0]))
		must(t, o.PressKeys("Tab"))
		must(t, o.TypeString(row[1]+"\n"))
	}
	must(t, o.TypeString("Total"))
	must(t, o.PressKeys("Tab"))
	must(t, o.Chord("Apple+M"))
	must(t, o.TypeString("Sum(B1:B4)"))
	o.Run(300)
	must(t, album.Screenshot(l, "formula"))
	must(t, o.PressKeys("Return"))
	o.Run(900)
	must(t, album.Screenshot(l, "budget"))

	// The figures copied, and the sheet set aside
	must(t, o.Drag(67, 84, 134, 119))
	o.Run(300)
	must(t, o.Chord("Apple+C"))
	o.Run(600)
	must(t, album.Screenshot(l, "copied"))
	must(t, o.ChooseFromMenu(100, 37))
	o.Run(1500)

	// A graph, with the figures pasted in
	must(t, o.DoubleClickAt(diskIcon.x, diskIcon.y))
	o.Run(1500)
	must(t, o.DoubleClickAt(70, 60))
	o.Run(3000)
	must(t, o.DoubleClickAt(34, 52))
	o.Run(9000)
	must(t, album.Screenshot(l, "graph-paper"))
	must(t, o.ClickAt(68, 68))
	o.Run(300)
	must(t, o.Chord("Apple+V"))
	o.Run(6000)
	must(t, album.Screenshot(l, "bars"))

	// A pie
	must(t, o.OpenMenu(495))
	must(t, album.Screenshot(l, "graph-menu"))
	must(t, o.MoveTo(495, 68))
	o.Run(20)
	o.Release()
	o.Run(6000)
	must(t, album.Screenshot(l, "pie"))
}
