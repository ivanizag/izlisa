package izlisa

import (
	"fmt"
	"sort"
	"strings"
)

/*
The keyboards the Lisa knew, by the id the keyboard sends after a reset. The
id has the manufacturer in its top two bits, the physical layout in the next
two and the legends of the keycaps in the low four (LIBHW's LEGENDS, Keyboard
Identification):

	manufacturer  00 TKC, 10 Keytronics
	layout        00 Old US (73 keys), 10 European (77), 11 Final US (76)

The system picks the characters of each key by the layout and the legends,
the low six bits: $3F the final US keyboard, $2F the UK, and the European
ones from $24 on. The boot ROM reads them too, for the language of its own
messages: German for $2E and $26, French for $2D and $27.

The keyboards here are all Keytronics, as the final US one is. The European
keyboards have one key more than the US one, < >, keycode $43, which the
frontends don't have yet.
*/
var keyboardIds = map[string]uint8{
	"us":    0xbf, // Final US
	"uk":    0xaf,
	"de":    0xae, // German
	"fr":    0xad, // French
	"it":    0xac, // Italian
	"se":    0xab, // Swedish
	"dk":    0xaa, // Danish
	"es":    0xa9, // Spanish and Latin American
	"ch-fr": 0xa7, // Swiss French
	"ch-de": 0xa6, // Swiss German
	"nl":    0xa5, // Dutch
	"ca-fr": 0xa4, // French Canadian
}

// DefaultKeyboard is the keyboard of a Lisa sold in the US
const DefaultKeyboard = "us"

// keyboardId is the id the COPS sends for a keyboard, by its name
func keyboardId(name string) (uint8, error) {
	if name == "" {
		name = DefaultKeyboard
	}
	if id, ok := keyboardIds[name]; ok {
		return id, nil
	}
	return 0, fmt.Errorf("the keyboard is one of %v, not %v", KeyboardNames(), name)
}

// KeyboardNames are the keyboards of the -keyboard option, in order
func KeyboardNames() string {
	names := make([]string, 0, len(keyboardIds))
	for name := range keyboardIds {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// Keyboard is the keyboard the Lisa has, by the name of -keyboard
func (l *Lisa) Keyboard() string {
	if l.config.Keyboard == "" {
		return DefaultKeyboard
	}
	return l.config.Keyboard
}
