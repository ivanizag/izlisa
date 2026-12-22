package lisalayout

import (
	"reflect"
	"testing"
)

func TestTyping(t *testing.T) {
	for _, c := range []struct {
		keyboard string
		r        rune
		want     [][]string
	}{
		{"us", 'a', [][]string{{"A"}}},
		{"us", 'A', [][]string{{"Shift", "A"}}},
		{"us", '!', [][]string{{"Shift", "1"}}},
		{"us", '~', [][]string{{"Shift", "`"}}},
		{"us", ' ', [][]string{{"Space"}}},
		{"us", '\n', [][]string{{"Return"}}},
		{"us", 'ß', [][]string{{"Option", "S"}}},
		{"us", 'é', [][]string{{"Option", "E"}, {"E"}}},
		{"us", 'ñ', [][]string{{"Option", "N"}, {"N"}}},
		{"us", '7', [][]string{{"7"}}},
		// German: QWERTZ, the umlauts on keys, and the accents first
		{"de", 'z', [][]string{{"Y"}}},
		{"de", 'Y', [][]string{{"Shift", "Z"}}},
		{"de", 'ü', [][]string{{"["}}},
		{"de", 'Ö', [][]string{{"Shift", ";"}}},
		{"de", 'ß', [][]string{{"-"}}},
		{"de", '"', [][]string{{"Shift", "2"}}},
		{"de", '>', [][]string{{"Shift", "<>"}}},
		{"de", 'é', [][]string{{"="}, {"E"}}},
		{"de", 'è', [][]string{{"Shift", "="}, {"E"}}},
		{"de", '^', [][]string{{"Shift", "\\"}, {"Space"}}},
		// Spanish
		{"es", 'ñ', [][]string{{";"}}},
		{"es", '¿', [][]string{{"Shift", "2"}}},
		// French: the digits are on the main block with Shift
		{"fr", '1', [][]string{{"Shift", "1"}}},
		{"fr", 'a', [][]string{{"Q"}}},
	} {
		got, ok := Typing(c.keyboard, c.r)
		if !ok || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: %q is %v, want %v", c.keyboard, c.r, got, c.want)
		}
	}
	if _, ok := Typing("us", '€'); ok {
		t.Error("€ is typed")
	}
}

// Every printable ASCII character can be typed on every keyboard
func TestTypingASCII(t *testing.T) {
	for name := range keycaps {
		var missing []rune
		for r := rune(' '); r < 0x7f; r++ {
			if _, ok := Typing(name, r); !ok {
				missing = append(missing, r)
			}
		}
		// The French Canadian keyboard has no '
		if name == "ca-fr" && string(missing) == "'" {
			continue
		}
		if len(missing) > 0 {
			t.Errorf("%v can't type %q", name, string(missing))
		}
	}
}
