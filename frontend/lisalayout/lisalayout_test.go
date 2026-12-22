package lisalayout

import "testing"

func TestEveryKeyHasACode(t *testing.T) {
	for _, key := range Lisa() {
		if _, ok := Codes[key.Name]; !ok {
			t.Errorf("%q has no keycode", key.Name)
		}
	}
}

func TestEveryCodeIsOnTheKeyboard(t *testing.T) {
	onIt := map[string]bool{}
	for _, key := range Lisa() {
		onIt[key.Name] = true
	}
	for name := range Codes {
		if !onIt[name] {
			t.Errorf("%q is not on the keyboard", name)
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
// shorter bottom row
func TestTheRowsAreFull(t *testing.T) {
	keys := Lisa()
	for y := 0.5; y < Rows; y++ {
		for x := 0.125; x < FullWidth; x += 0.25 {
			inGap := x > MainWidth && x < MainWidth+KeypadGap
			if y > Rows-1 && (x < BottomRowStart ||
				(x > BottomRowEnd && x < MainWidth)) {
				inGap = true
			}
			i := At(keys, x, y)
			if inGap != (i < 0) {
				t.Errorf("at %v,%v: key %v", x, y, i)
			}
		}
	}
	if w := Width(keys); w != FullWidth {
		t.Errorf("the keyboard is %v wide, want %v", w, FullWidth)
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
	owner := make(map[[2]int]string)
	for _, key := range Lisa() {
		for _, p := range key.Parts {
			// Quarter units, which every width and position is made of
			for x := int(p.X * 4); x < int((p.X+p.W)*4); x++ {
				for y := int(p.Y * 4); y < int((p.Y+p.H)*4); y++ {
					cell := [2]int{x, y}
					if other, taken := owner[cell]; taken && other != key.Name {
						t.Fatalf("%v and %v overlap at %v,%v",
							key.Name, other, float64(x)/4, float64(y)/4)
					}
					owner[cell] = key.Name
				}
			}
		}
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

// The labels are what the keys type, with Shift and Alpha Lock
func TestTyped(t *testing.T) {
	byName := map[string]Key{}
	for _, key := range Lisa() {
		byName[key.Name] = key
	}
	for _, c := range []struct {
		name             string
		shift, alphaLock bool
		want             string
	}{
		{"A", false, false, "a"},
		{"A", true, false, "A"},
		{"A", false, true, "A"},
		{"1", false, false, "1"},
		{"1", true, false, "!"},
		{"1", false, true, "1"},
		{"'", true, false, "\""},
		{"\\", true, false, "|"},
		{"Return", true, false, "Return"},
		{"Pad7", true, false, "7"},
		{"Space", true, false, ""},
	} {
		if got := byName[c.name].Typed(c.shift, c.alphaLock); got != c.want {
			t.Errorf("%q with shift %v and alpha lock %v types %q, want %q",
				c.name, c.shift, c.alphaLock, got, c.want)
		}
	}
}

// Every key of Shifted is on the keyboard
func TestShiftedKeysAreOnTheKeyboard(t *testing.T) {
	for name := range Shifted {
		if _, ok := Codes[name]; !ok {
			t.Errorf("%q has no keycode", name)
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
