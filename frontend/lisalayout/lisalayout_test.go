package lisalayout

import (
	"testing"

	"github.com/ivanizag/izmac/frontend/keylayout"
)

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
			i := keylayout.At(keys, x, y)
			if inGap != (i < 0) {
				t.Errorf("at %v,%v: key %v", x, y, i)
			}
		}
	}
	if w := keylayout.Width(keys); w != FullWidth {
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
