package izlisa

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

/*
What is on a disk of the Lisa: the icons, from the catalog of the Desktop
Manager, and the files of the OS, from the s-list. desktopName.go has how both
are read.

The Desktop Manager names the files of its icons by their numbers (APDM CAT,
GetObjPrefix): {T3} the tool 3, {D109T3} the document 109, of the tool 3, and
{F108} the folder 108.
*/

const (
	mddfBlocks    = 120
	mddfFreeCount = 186

	hentryModified = 54
)

// The kinds of icons, of FILERCOMM
const (
	kindFolder    = 3
	kindDocument  = 4
	kindPad       = 5
	kindFolderPad = 16
	kindTool      = 24
)

// objectKinds are the icons the Desktop Manager has on a disk
var objectKinds = map[int]string{
	kindFolder:    "folder",
	kindDocument:  "document",
	kindPad:       "stationery pad",
	6:             "wastebasket",
	8:             "calculator",
	10:            "preferences",
	11:            "preferences",
	kindFolderPad: "folder pad",
	17:            "clipboard",
	19:            "clock",
	kindTool:      "tool",
	25:            "diskette",
	26:            "diskette",
	27:            "diskette",
	28:            "hard disk",
	29:            "hard disk",
	30:            "hard disk",
}

// toolNames are the tools with a number of their own, of FILERCOMM, for a
// document on a disk without its tool
var toolNames = map[uint32]string{
	1:  "LisaWrite",
	2:  "LisaGraph",
	3:  "LisaCalc",
	4:  "LisaDraw",
	5:  "LisaList",
	8:  "LisaProject",
	10: "LisaTerminal",
	11: "Preferences",
	12: "Calculator",
	13: "Clock",
}

// lisaEpoch is the zero of the dates of the OS, in seconds (TIMEMGR)
var lisaEpoch = time.Date(1901, time.January, 1, 0, 0, 0, 0, time.UTC)

// lisaDate is a date of the OS, empty if it has none: 0, or $80000000 in the
// catalog
func lisaDate(seconds uint32) string {
	if seconds == 0 || seconds == 0x80000000 {
		return ""
	}
	return lisaEpoch.Add(time.Duration(seconds) * time.Second).Format("2006-01-02 15:04")
}

// diskIcons are the icons of a disk
type diskIcons struct {
	icons []catalogIcon
	names map[uint32]string
	tools map[uint32]string
}

func newDiskIcons(icons []catalogIcon) *diskIcons {
	d := &diskIcons{icons: icons, names: map[uint32]string{}, tools: map[uint32]string{}}
	for _, icon := range icons {
		d.names[icon.id] = iconName(icon)
		if icon.kind == kindTool {
			d.tools[icon.tool] = iconName(icon)
		}
	}
	return d
}

func iconName(icon catalogIcon) string {
	if icon.name == "" {
		return "(no name)"
	}
	return icon.name
}

func (d *diskIcons) toolName(tool uint32) string {
	if name, ok := d.tools[tool]; ok {
		return name
	}
	if name, ok := toolNames[tool]; ok {
		return name
	}
	return fmt.Sprintf("tool %v", tool)
}

func (d *diskIcons) describe(icon catalogIcon) string {
	text, ok := objectKinds[icon.kind]
	if !ok {
		text = fmt.Sprintf("kind %v", icon.kind)
	}
	switch icon.kind {
	case kindDocument, kindPad:
		text = d.toolName(icon.tool) + " " + text
	case kindTool:
		text = fmt.Sprintf("tool %v", icon.tool)
	}
	if icon.part != noPart {
		if icon.part < 0 {
			text += fmt.Sprintf(", part %v, the last", -icon.part)
		} else {
			text += fmt.Sprintf(", part %v", icon.part)
		}
	}
	return text
}

func (d *diskIcons) list(w io.Writer) {
	fmt.Fprintln(w, "\n  Icons on the Desktop, sizes in blocks:")
	listed := make([]bool, len(d.icons))
	line := func(i int, depth int) {
		listed[i] = true
		icon := d.icons[i]
		blocks := ""
		if icon.blocks > 0 {
			blocks = strconv.Itoa(icon.blocks)
		}
		text := fmt.Sprintf("    %-36s %6s  %-16s  %s", strings.Repeat("  ", depth)+iconName(icon),
			blocks, lisaDate(icon.created), d.describe(icon))
		fmt.Fprintln(w, text)
	}
	var inside func(parent uint32, depth int)
	inside = func(parent uint32, depth int) {
		for i, icon := range d.icons {
			if icon.parent == parent && !listed[i] {
				line(i, depth)
				inside(icon.id, depth+1)
			}
		}
	}
	inside(0, 0)
	// Those in an icon that isn't there
	for i := range d.icons {
		if !listed[i] {
			line(i, 0)
			inside(d.icons[i].id, 1)
		}
	}
}

var filePrefix = regexp.MustCompile(`^\{(?:([DF])(\d+))?(?:T(\d+))?\}`)

// owner is the icon a file is of, empty if none
func (d *diskIcons) owner(filename string) string {
	m := filePrefix.FindStringSubmatch(filename)
	if m == nil {
		return ""
	}
	if m[1] != "" {
		id, err := strconv.ParseUint(m[2], 10, 32)
		if err != nil {
			return ""
		}
		return d.names[uint32(id)]
	}
	tool, err := strconv.ParseUint(m[3], 10, 32)
	if err != nil {
		return ""
	}
	return d.toolName(uint32(tool))
}

// List writes the icons and the files on the disk
func (p *PramInfo) List(w io.Writer) {
	if p.volume == nil {
		fmt.Fprintln(w, "\n  Not a disk, nothing to list.")
		return
	}
	icons := newDiskIcons(catalogIcons(p.volume.file(catalogFile, catalogMaxSize)))
	if len(icons.icons) == 0 {
		fmt.Fprintln(w, "\n  No icons of the Desktop.")
	} else {
		icons.list(w)
	}

	files := p.volume.files()
	slices.SortStableFunc(files, func(a, b lisaFile) int {
		return cmp.Compare(strings.ToLower(lisaText(a.name())), strings.ToLower(lisaText(b.name())))
	})
	mddf := p.volume.image.data[p.volume.mddf*blockSize:]
	fmt.Fprintf(w, "\n  Files of the Lisa OS: %v, sizes in bytes. %v blocks free of %v.\n", len(files),
		binary.BigEndian.Uint32(mddf[mddfFreeCount:]), binary.BigEndian.Uint32(mddf[mddfBlocks:]))
	for _, f := range files {
		name := lisaText(f.name())
		text := fmt.Sprintf("    %-32s %10v  %-16s  %s", name, f.size,
			lisaDate(binary.BigEndian.Uint32(f.header[hentryModified:])), icons.owner(name))
		fmt.Fprintln(w, strings.TrimRight(text, " "))
	}
}
