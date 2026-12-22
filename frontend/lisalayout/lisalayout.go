/*
Package lisalayout is where the keys of the Lisa's US keyboard are, for a
frontend to draw them and to tell which one was clicked on. It is apart from
the frontend so that it can be tested without a display. Positions and sizes
are in key units, a unit the width of a letter key, from the top left of the
main block.

The keyboard has a main block of 15 units and a keypad of 4 to its right, in
five rows. The bottom row is shorter than the others and centred under them:
Option, the Apple key, the space bar, Enter and another Option.

The keycodes are those of the "Final US Layout" of LIBHW's LEGENDS, which
has the whole matrix: the boot ROM's AsciiTable (ROM H $38BC) has most of
them by position, but none for the keys it has no use for, Enter $46, the
right Option $4E, backslash $42, the left Option $7C and backquote $68. The
two last are the other way round on the old US keyboard, and the system
swaps them for it.
*/
package lisalayout

import "strings"

const (
	// MainWidth is the width of the main block
	MainWidth = 15

	// KeypadGap is the space between the main block and the keypad
	KeypadGap = 0.5

	// FullWidth is the width of the keyboard
	FullWidth = MainWidth + KeypadGap + 4

	// Rows is how many rows of keys there are
	Rows = 5

	// The bottom row is shorter than the others, with the case showing at
	// both ends: from BottomRowStart to BottomRowEnd
	BottomRowStart = 1.25
	BottomRowEnd   = 13.75
)

// Codes are the keycodes of the keys by name
var Codes = map[string]uint8{
	"Clear": 0x20, "Pad-": 0x21, "Pad+": 0x22, "Pad*": 0x23,
	"Pad7": 0x24, "Pad8": 0x25, "Pad9": 0x26, "Pad/": 0x27,
	"Pad4": 0x28, "Pad5": 0x29, "Pad6": 0x2a, "Pad,": 0x2b,
	"Pad.": 0x2c, "Pad2": 0x2d, "Pad3": 0x2e, "PadEnter": 0x2f,
	"Pad0": 0x49, "Pad1": 0x4d,

	"-": 0x40, "=": 0x41, "\\": 0x42, "P": 0x44, "Backspace": 0x45,
	"Enter": 0x46, "Return": 0x48, "/": 0x4c, "OptionRight": 0x4e,
	"9": 0x50, "0": 0x51, "U": 0x52, "I": 0x53, "J": 0x54, "K": 0x55,
	"[": 0x56, "]": 0x57, "M": 0x58, "L": 0x59, ";": 0x5a, "'": 0x5b,
	"Space": 0x5c, ",": 0x5d, ".": 0x5e, "O": 0x5f,
	"E": 0x60, "6": 0x61, "7": 0x62, "8": 0x63, "5": 0x64, "R": 0x65,
	"T": 0x66, "Y": 0x67, "`": 0x68, "F": 0x69, "G": 0x6a, "H": 0x6b,
	"V": 0x6c, "C": 0x6d, "B": 0x6e, "N": 0x6f,
	"A": 0x70, "2": 0x71, "3": 0x72, "4": 0x73, "1": 0x74, "Q": 0x75,
	"S": 0x76, "W": 0x77, "Tab": 0x78, "Z": 0x79, "X": 0x7a, "D": 0x7b,
	"<>": 0x43, "Option": 0x7c, "AlphaLock": 0x7d, "Shift": 0x7e, "Apple": 0x7f,
}

type spec struct {
	name, label string
	width       float64
}

func k(name string) spec {
	return spec{name, name, 1}
}

func wide(name string, label string, width float64) spec {
	return spec{name, label, width}
}

// row lays keys out left to right from a point
func row(x float64, y float64, specs ...spec) []Key {
	keys := make([]Key, 0, len(specs))
	for _, s := range specs {
		keys = append(keys, Key{
			Name:  s.name,
			Label: s.label,
			Parts: []Rect{{X: x, Y: y, W: s.width, H: 1}},
		})
		x += s.width
	}
	return keys
}

func pad(name string, label string) spec {
	return spec{name, label, 1}
}

// Lisa is the US keyboard of the Lisa 2
func Lisa() []Key {
	var keys []Key
	add := func(k []Key) { keys = append(keys, k...) }

	add(row(0, 0, k("`"), k("1"), k("2"), k("3"), k("4"), k("5"), k("6"),
		k("7"), k("8"), k("9"), k("0"), k("-"), k("="),
		wide("Backspace", "Backspace", 2)))
	add(row(0, 1, wide("Tab", "Tab", 1.5), k("Q"), k("W"), k("E"), k("R"),
		k("T"), k("Y"), k("U"), k("I"), k("O"), k("P"), k("["), k("]"),
		wide("\\", "\\", 1.5)))
	add(row(0, 2, wide("AlphaLock", "Alpha Lock", 1.75), k("A"), k("S"),
		k("D"), k("F"), k("G"), k("H"), k("J"), k("K"), k("L"), k(";"),
		k("'"), wide("Return", "Return", 2.25)))
	add(row(0, 3, wide("Shift", "Shift", 2.25), k("Z"), k("X"), k("C"),
		k("V"), k("B"), k("N"), k("M"), k(","), k("."), k("/"),
		wide("Shift", "Shift", 2.75)))
	return append(keys, bottomAndKeypad()...)
}

/*
European is the keyboard of the Lisa 2 sold in Europe, 77 keys, one more
than the US one: the < > key, $43, between a shorter left Shift and Z. The
top row starts half a key in, with a shorter Backspace; Return is two rows
tall and narrow, at the right end of the rows of Tab and Alpha Lock, which
are as wide as each other; and the backslash key, $42, is the last of the
row of Alpha Lock, before Return. Its keycaps are the country's, which the
keys are named after the US ones of the same keycodes. From a photograph of
a French Lisa 2: the widths are those of the nearest quarter of a key.
*/
func European() []Key {
	var keys []Key
	add := func(k []Key) { keys = append(keys, k...) }

	add(row(0.5, 0, k("`"), k("1"), k("2"), k("3"), k("4"), k("5"), k("6"),
		k("7"), k("8"), k("9"), k("0"), k("-"), k("="),
		wide("Backspace", "Backspace", 1.5)))
	add(row(0, 1, wide("Tab", "Tab", 2), k("Q"), k("W"), k("E"), k("R"),
		k("T"), k("Y"), k("U"), k("I"), k("O"), k("P"), k("["), k("]")))
	add(row(0, 2, wide("AlphaLock", "Alpha Lock", 2), k("A"), k("S"),
		k("D"), k("F"), k("G"), k("H"), k("J"), k("K"), k("L"), k(";"),
		k("'"), k("\\")))
	keys = append(keys, Key{
		Name:  "Return",
		Label: "Return",
		Parts: []Rect{{X: 14, Y: 1, W: 1, H: 2}},
	})
	add(row(0, 3, wide("Shift", "Shift", 1.25), wide("<>", "<", 1), k("Z"),
		k("X"), k("C"), k("V"), k("B"), k("N"), k("M"), k(","), k("."),
		k("/"), wide("Shift", "Shift", 2.75)))
	return append(keys, bottomAndKeypad()...)
}

// ForKeyboard is the layout of a keyboard of the -keyboard option, with
// what its keys type: the US one for us, and the European one for the
// others, the UK's too
func ForKeyboard(name string) []Key {
	if name == "" {
		name = "us"
	}
	keys := European()
	if name == "us" {
		keys = Lisa()
	}
	for i, key := range keys {
		caps, ok := keycaps[name][key.Name]
		if !ok {
			caps, ok = keycaps["us"][key.Name]
		}
		if ok {
			keys[i].Caps = &caps
		}
	}
	return keys
}

// bottomAndKeypad are the bottom row and the keypad, the same on both
func bottomAndKeypad() []Key {
	var keys []Key
	add := func(k []Key) { keys = append(keys, k...) }
	add(row(BottomRowStart, 4, wide("Option", "Option", 1.25),
		wide("Apple", "Apple", 1.25), wide("Space", "", 7.25),
		wide("Enter", "Enter", 1.5), wide("OptionRight", "Option", 1.25)))

	x := MainWidth + KeypadGap
	add(row(x, 0, pad("Clear", "Clear"), pad("Pad-", "-"), pad("Pad+", "+"),
		pad("Pad*", "*")))
	add(row(x, 1, pad("Pad7", "7"), pad("Pad8", "8"), pad("Pad9", "9"),
		pad("Pad/", "/")))
	add(row(x, 2, pad("Pad4", "4"), pad("Pad5", "5"), pad("Pad6", "6"),
		pad("Pad,", ",")))
	add(row(x, 3, pad("Pad1", "1"), pad("Pad2", "2"), pad("Pad3", "3")))
	add(row(x, 4, wide("Pad0", "0", 2), pad("Pad.", ".")))
	keys = append(keys, Key{
		Name:  "PadEnter",
		Label: "Enter",
		Parts: []Rect{{X: x + 3, Y: 3, W: 1, H: 2}},
	})
	return keys
}

// Shifted are the characters the keys of the main block type with Shift, by
// the key's name. The letters type their capital.
var Shifted = map[string]string{
	"`": "~", "1": "!", "2": "@", "3": "#", "4": "$", "5": "%", "6": "^",
	"7": "&", "8": "*", "9": "(", "0": ")", "-": "_", "=": "+", "[": "{",
	"]": "}", "\\": "|", ";": ":", "'": "\"", ",": "<", ".": ">", "/": "?",
}

/*
Typed is what a key types, to label it with, by Shift, Alpha Lock and
Option, as the Lisa picks it: Shift wins over Alpha Lock, which capitalizes
the letters only. A key that types nothing so, as the keypad's arrows alone,
shows what it types with Shift; an accent that waits for the next key shows
alone; and the keys that type no character keep their name.
*/
func (key Key) Typed(shift, alphaLock, option bool) string {
	if key.Caps == nil {
		return key.Label
	}
	layer := 0
	if option {
		layer = 3
	}
	plane := layer
	if shift {
		plane += 2
	} else if alphaLock {
		plane++
	}
	typed := key.Caps[plane]
	if typed == "" {
		typed = key.Caps[layer+2]
	}
	if accent, ok := accents[typed]; ok {
		return accent
	}
	return strings.TrimSpace(typed)
}

// accents are the accents that wait for the next key, by their combining
// marks, as they show alone
var accents = map[string]string{
	"\u0300": "`", "\u0301": "´", "\u0302": "^", "\u0303": "~", "\u0308": "¨",
}

// Dead is whether the key types, with Shift and Option so, an accent that
// waits for the next key
func (key Key) Dead(shift, option bool) bool {
	if key.Caps == nil {
		return false
	}
	plane := 0
	if option {
		plane = 3
	}
	if shift {
		plane += 2
	}
	_, ok := accents[key.Caps[plane]]
	return ok
}

// HasKeycaps is whether there is what the keys type for a keyboard of the
// -keyboard option
func HasKeycaps(name string) bool {
	_, ok := keycaps[name]
	return ok
}
