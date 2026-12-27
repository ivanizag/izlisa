package lisalayout

/*
Typing is how to type a character on a keyboard of the -keyboard option:
the keys to press, a chord at a time, modifiers first. A character on a key
is that key, alone, with Shift, with Option or with both, the main block
before the keypad. A letter with an accent that no key has is the key of the
accent, which waits for the next key, and then the letter; and an accent
alone is its key and then the space bar. The letters each accent falls on
are those of the system's table (DKDTable, in LIBHW's KEYBD).
*/
func Typing(keyboard string, r rune) ([][]string, bool) {
	switch r {
	case '\n':
		return [][]string{{"Return"}}, true
	case '\t':
		return [][]string{{"Tab"}}, true
	}
	if keyboard == "" {
		keyboard = "us"
	}
	t, ok := typings[keyboard]
	if !ok {
		return nil, false
	}
	if chord, ok := t.direct[r]; ok {
		return [][]string{chord}, true
	}
	for mark, letters := range composed {
		for base, accented := range letters {
			if accented != r {
				continue
			}
			dead, ok := t.dead[mark]
			if !ok {
				continue
			}
			if chord, ok := t.direct[base]; ok {
				return [][]string{dead, chord}, true
			}
		}
	}
	return nil, false
}

// composed are the letters each accent falls on, and the space bar for the
// accent alone, by the accent's combining mark
var composed = map[string]map[rune]rune{
	"\u0302": {'a': 'â', 'e': 'ê', 'i': 'î', 'o': 'ô', 'u': 'û', ' ': '^'},
	"\u0300": {'a': 'à', 'A': 'À', 'e': 'è', 'i': 'ì', 'o': 'ò', 'u': 'ù', ' ': '`'},
	"\u0303": {'a': 'ã', 'A': 'Ã', 'n': 'ñ', 'N': 'Ñ', 'o': 'õ', 'O': 'Õ', ' ': '~'},
	"\u0301": {'a': 'á', 'e': 'é', 'E': 'É', 'i': 'í', 'o': 'ó', 'u': 'ú', ' ': '´'},
	"\u0308": {'a': 'ä', 'A': 'Ä', 'e': 'ë', 'i': 'ï', 'o': 'ö', 'O': 'Ö', 'u': 'ü',
		'U': 'Ü', 'y': 'ÿ', ' ': '¨'},
}

// typing is, for a keyboard, the chord of each character on a key, and of
// each accent that waits for the next key
type typing struct {
	direct map[rune][]string
	dead   map[string][]string
}

var typings = func() map[string]typing {
	all := map[string]typing{}
	for name := range keycaps {
		t := typing{direct: map[rune][]string{}, dead: map[string][]string{}}
		keys := ForKeyboard(name)
		// The planes of keycaps typed with the modifiers, from the fewest
		planes := []struct {
			plane     int
			modifiers []string
		}{{0, nil}, {2, []string{"Shift"}}, {3, []string{"Option"}},
			{5, []string{"Option", "Shift"}}}
		for _, keypad := range []bool{false, true} {
			for _, p := range planes {
				for _, key := range keys {
					if key.Caps == nil || isKeypad(key.Name) != keypad {
						continue
					}
					typed := key.Caps[p.plane]
					chord := append(append([]string{}, p.modifiers...), key.Name)
					if _, ok := composed[typed]; ok {
						if _, seen := t.dead[typed]; !seen {
							t.dead[typed] = chord
						}
						continue
					}
					runes := []rune(typed)
					if len(runes) != 1 {
						continue
					}
					if _, seen := t.direct[runes[0]]; !seen {
						t.direct[runes[0]] = chord
					}
				}
			}
		}
		all[name] = t
	}
	return all
}()

func isKeypad(name string) bool {
	return name == "Clear" || len(name) > 3 && name[:3] == "Pad"
}
