package izlisa

import (
	"testing"

	"github.com/ivanizag/izlisa/frontend/shared/lisalayout"
)

// The COPS sends the id of the keyboard of the configuration
func TestKeyboardIdOfTheConfiguration(t *testing.T) {
	for _, c := range []struct {
		keyboard string
		id       uint8
	}{
		{"", 0xbf},
		{"us", 0xbf},
		{"uk", 0xaf},
		{"de", 0xae},
		{"es", 0xa9},
	} {
		config := NewConfiguration()
		config.Keyboard = c.keyboard
		l := newLisa(config, make([]uint8, romSize))
		if l.cops.keyboardId != c.id {
			t.Errorf("keyboard %q sends $%02x, want $%02x", c.keyboard, l.cops.keyboardId, c.id)
		}
	}
}

// A keyboard the Lisa didn't have is refused
func TestUnknownKeyboard(t *testing.T) {
	config := NewConfiguration()
	config.Keyboard = "klingon"
	if err := config.Validate(); err == nil {
		t.Error("klingon taken as a keyboard")
	}
}

// The ids are Keytronics keyboards of the final US or the European layout
func TestKeyboardIdsAreKeytronics(t *testing.T) {
	for name, id := range keyboardIds {
		layout := id >> 4 & 3
		if id>>6 != 2 || (layout != 2 && layout != 3) {
			t.Errorf("%v is $%02x", name, id)
		}
	}
}

// Every keyboard has what its keys type, for the keyboard under the screen
func TestKeyboardsHaveKeycaps(t *testing.T) {
	for name := range keyboardIds {
		if !lisalayout.HasKeycaps(name) {
			t.Errorf("%v has no keycaps", name)
		}
	}
}
