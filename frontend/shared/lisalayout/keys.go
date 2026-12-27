package lisalayout

// The types and functions below are copied from izmac's frontend/keylayout,
// unchanged but for the comments.

/*
Key is a key of the keyboard: its name in Codes, what is printed on it and
where it is. Most keys have one part; the keypad's Enter has one two rows
tall. The label goes on the last part.
*/
type Key struct {
	Name  string
	Label string
	Parts []Rect
	// Caps is what the key types on its keyboard, as in keycaps; nil for
	// the keys that type no character
	Caps *[6]string
}

// Rect is a part of a key, the gap around it included
type Rect struct {
	X, Y, W, H float64
}

// Width is how wide a layout is
func Width(keys []Key) float64 {
	width := 0.0
	for _, key := range keys {
		for _, p := range key.Parts {
			width = max(width, p.X+p.W)
		}
	}
	return width
}

// At is the index of the key at a point, or -1. A key takes the whole of its
// place, the gap around it included, so that no point falls between two.
func At(keys []Key, x float64, y float64) int {
	for i, key := range keys {
		for _, p := range key.Parts {
			if x >= p.X && x < p.X+p.W && y >= p.Y && y < p.Y+p.H {
				return i
			}
		}
	}
	return -1
}
