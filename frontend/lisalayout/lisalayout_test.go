package lisalayout

import "testing"

// layouts are the keyboards to test, by name
var layouts = map[string]func() []Key{"us": Lisa, "european": European}

func TestEveryKeyHasACode(t *testing.T) {
	for layout, keys := range layouts {
		for _, key := range keys() {
			if _, ok := Codes[key.Name]; !ok {
				t.Errorf("%v: %q has no keycode", layout, key.Name)
			}
		}
	}
}

// Every keycode is on the European keyboard, and all but its < > on the US
func TestEveryCodeIsOnTheKeyboard(t *testing.T) {
	for layout, keys := range layouts {
		onIt := map[string]bool{}
		for _, key := range keys() {
			onIt[key.Name] = true
		}
		for name := range Codes {
			if !onIt[name] && !(layout == "us" && name == "<>") {
				t.Errorf("%v: %q is not on the keyboard", layout, name)
			}
		}
	}
}

func TestTheCodesAreAllDifferent(t *testing.T) {
	seen := map[uint8]string{}
	for name, code := range Codes {
		if other, ok := seen[code]; ok {
			t.Errorf("%q and %q are both $%02x", name, other, code)
		}
		seen[code] = name
	}
}

// The rows fill the main block and the keypad, but for the ends of the
// shorter bottom row, and on the European keyboard the start of the top row
func TestTheRowsAreFull(t *testing.T) {
	for layout, layoutKeys := range layouts {
		keys := layoutKeys()
		for y := 0.5; y < Rows; y++ {
			for x := 0.125; x < FullWidth; x += 0.25 {
				inGap := x > MainWidth && x < MainWidth+KeypadGap
				if y > Rows-1 && (x < BottomRowStart ||
					(x > BottomRowEnd && x < MainWidth)) {
					inGap = true
				}
				if layout == "european" && y < 1 && x < 0.5 {
					inGap = true
				}
				i := At(keys, x, y)
				if inGap != (i < 0) {
					t.Errorf("%v: at %v,%v: key %v", layout, x, y, i)
				}
			}
		}
		if w := Width(keys); w != FullWidth {
			t.Errorf("%v: the keyboard is %v wide, want %v", layout, w, FullWidth)
		}
	}
}

// Some keys checked against the ROM's table of keycodes to ASCII
func TestCodesFromTheRom(t *testing.T) {
	for name, code := range map[string]uint8{
		"Return": 0x48, "Backspace": 0x45, "Space": 0x5c, "Tab": 0x78,
		"A": 0x70, "1": 0x74, "2": 0x71, "Clear": 0x20, "PadEnter": 0x2f,
	} {
		if Codes[name] != code {
			t.Errorf("%q is $%02x, want $%02x", name, Codes[name], code)
		}
	}
}

func TestTheKeysDoNotOverlap(t *testing.T) {
	for layout, keys := range layouts {
		owner := make(map[[2]int]string)
		for _, key := range keys() {
			for _, p := range key.Parts {
				// Quarter units, which every width and position is made of
				for x := int(p.X * 4); x < int((p.X+p.W)*4); x++ {
					for y := int(p.Y * 4); y < int((p.Y+p.H)*4); y++ {
						cell := [2]int{x, y}
						if other, taken := owner[cell]; taken && other != key.Name {
							t.Fatalf("%v: %v and %v overlap at %v,%v", layout,
								key.Name, other, float64(x)/4, float64(y)/4)
						}
						owner[cell] = key.Name
					}
				}
			}
		}
	}
}

// The European keyboard's Return is two rows tall, and its < > is left of Z
func TestEuropeanKeys(t *testing.T) {
	keys := European()
	for _, c := range []struct {
		x, y float64
		name string
	}{
		{14.5, 1.5, "Return"}, {14.5, 2.5, "Return"},
		{13.5, 2.5, "\\"}, {1.5, 3.5, "<>"}, {2.5, 3.5, "Z"},
	} {
		if i := At(keys, c.x, c.y); i < 0 || keys[i].Name != c.name {
			t.Errorf("at %v,%v: key %v, want %v", c.x, c.y, i, c.name)
		}
	}
	if ForKeyboard("de")[0].Parts[0].X != 0.5 || ForKeyboard("us")[0].Parts[0].X != 0 {
		t.Error("the keyboards of -keyboard are not their layouts")
	}
}

func TestAtFindsTheKeyUnderThePoint(t *testing.T) {
	keys := Lisa()
	for _, c := range []struct {
		x, y float64
		name string
	}{
		{BottomRowStart + 0.1, 4.5, "Option"},
		{MainWidth/2.0 + 0.5, 4.5, "Space"},
		// Both rows of the keypad's Enter
		{MainWidth + KeypadGap + 3.5, 3.5, "PadEnter"},
		{MainWidth + KeypadGap + 3.5, 4.5, "PadEnter"},
	} {
		i := At(keys, c.x, c.y)
		if i < 0 || keys[i].Name != c.name {
			got := "nothing"
			if i >= 0 {
				got = keys[i].Name
			}
			t.Errorf("at %v,%v found %v, wanted %v", c.x, c.y, got, c.name)
		}
	}

	// The gap between the main block and the keypad, and the ends of the
	// short bottom row, are no key
	for _, p := range [][2]float64{{MainWidth + 0.25, 0.5}, {0.5, 4.5}, {MainWidth - 0.5, 4.5}} {
		if i := At(keys, p[0], p[1]); i >= 0 {
			t.Errorf("%v,%v is %v", p[0], p[1], keys[i].Name)
		}
	}
}

// The labels are what the keys type, with Shift, Alpha Lock and Option
func TestTyped(t *testing.T) {
	for _, c := range []struct {
		keyboard, name           string
		shift, alphaLock, option bool
		want                     string
	}{
		{"us", "A", false, false, false, "a"},
		{"us", "A", true, false, false, "A"},
		{"us", "A", false, true, false, "A"},
		{"us", "1", false, false, false, "1"},
		{"us", "1", true, false, false, "!"},
		{"us", "1", false, true, false, "1"},
		{"us", "'", true, false, false, "\""},
		{"us", "\\", true, false, false, "|"},
		{"us", "Return", true, false, false, "Return"},
		{"us", "Pad7", true, false, false, "7"},
		{"us", "Space", true, false, false, ""},
		{"us", "S", false, false, true, "ß"},
		{"us", "E", false, false, true, "´"},
		{"us", "A", false, true, true, "Å"},
		{"us", "`", false, false, false, "`"},
		{"us", "`", true, false, false, "~"},
		// The keypad's arrows show what the keys type with Shift
		{"us", "Pad+", false, false, false, "+"},
		{"us", "Pad,", false, false, false, ","},
		// German: QWERTZ, the umlauts, and the keys that differ by Shift
		{"de", "Y", false, false, false, "z"},
		{"de", "Z", true, false, false, "Y"},
		{"de", "[", false, false, false, "ü"},
		{"de", "[", false, true, false, "Ü"},
		{"de", "2", true, false, false, "\""},
		{"de", "-", false, false, false, "ß"},
		{"de", "=", false, false, false, "´"},
		{"de", "`", false, false, false, "@"},
		{"de", "<>", true, false, false, ">"},
		{"de", "Pad.", false, false, false, ","},
		{"de", "Pad,", false, false, false, "."},
		// French: AZERTY, with the digits by Shift
		{"fr", "Q", false, false, false, "a"},
		{"fr", "A", false, false, false, "q"},
		{"fr", "2", false, false, false, "é"},
		{"fr", "2", true, false, false, "2"},
		// The UK's < > key is the backslash key of the US keyboard
		{"uk", "<>", false, false, false, "\\"},
		{"uk", "3", true, false, false, "£"},
		{"es", ";", false, false, false, "ñ"},
	} {
		byName := map[string]Key{}
		for _, key := range ForKeyboard(c.keyboard) {
			byName[key.Name] = key
		}
		key, ok := byName[c.name]
		if !ok {
			t.Errorf("%v has no %q", c.keyboard, c.name)
			continue
		}
		if got := key.Typed(c.shift, c.alphaLock, c.option); got != c.want {
			t.Errorf("%v: %q with shift %v, alpha lock %v and option %v types %q, want %q",
				c.keyboard, c.name, c.shift, c.alphaLock, c.option, got, c.want)
		}
	}
}

// The accents that wait for the next key are told apart
func TestDead(t *testing.T) {
	byName := map[string]Key{}
	for _, key := range ForKeyboard("de") {
		byName[key.Name] = key
	}
	if !byName["="].Dead(false, false) || !byName["="].Dead(true, false) ||
		byName["-"].Dead(false, false) {
		t.Error("the accents of the German keyboard")
	}
}

// Every keyboard of -keyboard has its keycaps, on keys of its layout
func TestKeycapsAreOnTheKeyboard(t *testing.T) {
	for name, caps := range keycaps {
		onIt := map[string]bool{}
		for _, key := range ForKeyboard(name) {
			onIt[key.Name] = true
		}
		for key := range caps {
			if !onIt[key] {
				t.Errorf("%v: %q is not on its keyboard", name, key)
			}
		}
	}
	if len(keycaps) != 12 {
		t.Errorf("%v keyboards", len(keycaps))
	}
}

// Shifted, which the operator types with, is what the US keyboard types
// with Shift
func TestShiftedIsTheUSKeyboard(t *testing.T) {
	for name, shifted := range Shifted {
		if caps, ok := keycaps["us"][name]; !ok || caps[2] != shifted {
			t.Errorf("%q types %q with Shift, Shifted says %q", name, caps[2], shifted)
		}
	}
}

// The backquote and the left Option are those of the final US keyboard, as
// LIBHW's LEGENDS has them: the other way round they type ` with Option
func TestBackquoteAndOption(t *testing.T) {
	if Codes["`"] != 0x68 || Codes["Option"] != 0x7c || Codes["OptionRight"] != 0x4e {
		t.Errorf("` is $%02x, Option $%02x and the right Option $%02x",
			Codes["`"], Codes["Option"], Codes["OptionRight"])
	}
}
