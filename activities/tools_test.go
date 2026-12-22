package activities

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/operator"
)

// point is a place on the screen of the Lisa
type point struct{ x, y int }

/*
officeTool is one of the seven tools of the Office System, as it comes on its
diskette. Where the icons of the tool and its stationery pad are in the
window of the diskette, as the Office System puts it the first time.
*/
type officeTool struct {
	diskette string
	icon     point // the diskette on the desktop
	tool     point
	pad      point
}

var (
	toolLisaCalc    = officeTool{lisaCalc, point{658, 296}, point{219, 213}, point{340, 213}}
	toolLisaDraw    = officeTool{lisaDraw, point{658, 296}, point{213, 194}, point{337, 194}}
	toolLisaGraph   = officeTool{lisaGraph, point{658, 296}, point{220, 202}, point{344, 202}}
	toolLisaList    = officeTool{lisaList, point{658, 296}, point{216, 207}, point{338, 207}}
	toolLisaProject = officeTool{lisaProject, point{658, 296}, point{217, 193}, point{341, 193}}
	toolLisaWrite   = officeTool{lisaWrite1, point{660, 285}, point{464, 218}, point{222, 218}}
)

// The Disk icon at the bottom right, where the tools are dragged to
var diskIcon = point{660, 344}

/*
installTool copies a tool and its stationery pad from its diskette to the
ProFile, and ejects the diskette. The tool is a master copy that can't be
moved: it is duplicated on the diskette, and the duplicate dragged to the
Disk. For most tools that is the first copy, and the Lisa asks to tie it to
this Lisa; LisaWrite 3.1 doesn't ask.
*/
func installTool(t *testing.T, o *operator.Operator, tool officeTool, album *Album) {
	installToolFrom(t, o, tool, officeDiskette(t, tool.diskette), album)
}

// installToolFrom installs a tool from a diskette image of the caller's
func installToolFrom(t *testing.T, o *operator.Operator, tool officeTool, diskette string, album *Album) {
	l := o.Lisa()
	snap := func(name string) {
		if album != nil {
			must(t, album.Screenshot(l, name))
		}
	}
	must(t, l.InsertDiskette(diskette))
	o.Run(1500)
	snap("diskette")
	must(t, o.DoubleClickAt(tool.icon.x, tool.icon.y))
	o.Run(1500)
	snap("diskette-window")

	// The pad moves as it is
	must(t, o.Drag(tool.pad.x, tool.pad.y, diskIcon.x, diskIcon.y))
	o.Run(3000)

	// The tool, duplicated first
	must(t, o.ClickAt(tool.tool.x, tool.tool.y))
	o.Run(300)
	must(t, o.OpenMenu(100))
	snap("duplicate")
	must(t, o.MoveTo(100, 98))
	o.Run(20)
	o.Release()
	o.Run(3000)
	must(t, o.Drag(tool.tool.x+25, tool.tool.y+15, diskIcon.x, diskIcon.y))
	if o.WaitUntil(30, func() bool { return asksQuestion(l) }) {
		o.Run(60)
		snap("first-copy")
		must(t, o.ClickAt(607, 160))
	}
	o.Run(6000)
	snap("tool-copied")

	// Out goes the diskette
	must(t, o.ClickAt(tool.icon.x, tool.icon.y))
	o.Run(300)
	must(t, o.Chord("Apple+E"))
	if !o.WaitUntil(120, func() bool { return !l.HasDiskette() }) {
		t.Fatalf("%v was not ejected", tool.diskette)
	}
	o.Run(600)
	snap("ejected")
}

/*
toolsProfile is a ProFile with the Office System and its six tools
installed, LisaGraph with them, and the diskettes out. It is made once and
kept in the cache, and each call has a copy of it.
*/
func toolsProfile(t *testing.T) string {
	cached := filepath.Join(cacheFolder, "profile-tools.dc42")
	if _, err := os.Stat(cached); err != nil {
		profile := installedProfile(t)
		_, o := startOffice(t, profile)
		for _, tool := range []officeTool{toolLisaWrite, toolLisaCalc,
			toolLisaGraph, toolLisaDraw, toolLisaProject, toolLisaList} {
			installTool(t, o, tool, nil)
		}
		switchOff(t, o)
		data, err := os.ReadFile(profile)
		must(t, err)
		must(t, os.WriteFile(cached, data, 0o644))
	}
	return copyOf(t, cached)
}

// switchOff presses the power switch and waits for the Lisa to be off, its
// disks written
func switchOff(t *testing.T, o *operator.Operator) {
	t.Helper()
	l := o.Lisa()
	l.PowerKey()
	if !o.WaitUntil(120, l.IsPoweredOff) {
		t.Fatal("the Lisa did not switch off")
	}
	must(t, l.Flush())
}

// asksQuestion tells if the screen has the black diamond of a question to the
// user, as the Office System shows them in the top left
func asksQuestion(l *izlisa.Lisa) bool {
	screen := l.Screen()
	for x := 80; x < 115; x++ {
		if screen.GrayAt(x, 85).Y != 0 {
			return false
		}
	}
	return true
}
