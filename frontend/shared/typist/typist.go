/*
Package typist types text on the keyboard of the Lisa a frame at a time, while
the machine runs: what a paste of the host's clipboard is. The Lisa sees keys
going down and up, so it works on whatever is running, and knows nothing of
clipboards.
*/
package typist

import (
	"strings"

	"github.com/ivanizag/izlisa/frontend/shared/lisalayout"
)

// Keyboard is what the typist types on, the Lisa
type Keyboard interface {
	KeyEvent(code uint8, down bool)
	// KeysWaiting is how many keys the system has to read yet, if it is known
	KeysWaiting() (int, bool)
}

/*
The pace, in frames: how long a key is down, the wait after it, and the time
between a modifier and what goes with it.

That is as fast as it goes. LisaWrite stops for a moment now and then, longer
as the document grows, so on the Lisa OS a key waits until the ones before have
been read, for patienceFrames at most: something may be asking a question, that
nobody will answer with a key. That is not only for speed. After some 25,000
characters typed on a sheet, LisaWrite drops what is typed while it is stopped,
also at the pace of a person: one or two characters this way, and nine typing
ahead. On a system that doesn't tell, the pace is all there is.
*/
const (
	keyFrames      = 2
	gapFrames      = 2
	modifierFrames = 1
	waitingKeys    = 1
	patienceFrames = 600
)

// event is a key going down or up, and the frames to wait after it
type event struct {
	code uint8
	down bool
	wait int
}

// Typist types a text. The zero one has nothing to type.
type Typist struct {
	k      Keyboard
	layout string
	text   []rune
	events []event
	wait   int
	held   []uint8

	// patience is the frames left to wait for the keys before
	patience int
}

/*
New is a typist for a text, on a keyboard of -keyboard. The characters no key
types are left out, and returned, each once.
*/
func New(k Keyboard, layout string, text string) (*Typist, []rune) {
	t := &Typist{k: k, layout: layout, patience: patienceFrames}
	var missing []rune
	seen := map[rune]bool{}
	for _, r := range newLines.Replace(text) {
		if _, ok := lisalayout.Typing(layout, r); ok {
			t.text = append(t.text, r)
			continue
		}
		plain, ok := t.plain(r)
		if ok {
			t.text = append(t.text, plain...)
		} else if !seen[r] {
			seen[r] = true
			missing = append(missing, r)
		}
	}
	return t, missing
}

var newLines = strings.NewReplacer("\r\n", "\n", "\r", "\n")

// plainer are characters word processors put in, as the ones of a typewriter,
// for the keyboards that don't have them
var plainer = map[rune]string{
	'‘': "'", '’': "'", '“': `"`, '”': `"`, '–': "-", '—': "-", '…': "...",
	'\u00a0': " ", '\u202f': " ", '\u2011': "-",
	// Marks of the text, that print nothing
	'\ufeff': "", '\u200b': "", '\u00ad': "",
}

func (t *Typist) plain(r rune) ([]rune, bool) {
	s, ok := plainer[r]
	if !ok {
		return nil, false
	}
	for _, p := range s {
		if _, ok := lisalayout.Typing(t.layout, p); !ok {
			return nil, false
		}
	}
	return []rune(s), true
}

// Left is how many characters are still to be typed, the one at hand included
func (t *Typist) Left() int {
	if t == nil {
		return 0
	}
	if len(t.events) > 0 || t.wait > 0 {
		return len(t.text) + 1
	}
	return len(t.text)
}

// Frame does what is due before a frame of the Lisa
func (t *Typist) Frame() {
	if t.wait > 0 {
		t.wait--
		return
	}
	if len(t.events) == 0 {
		if len(t.text) == 0 {
			return
		}
		if waiting, ok := t.k.KeysWaiting(); ok && waiting >= waitingKeys && t.patience > 0 {
			t.patience--
			return
		}
		t.patience = patienceFrames
		chords, _ := lisalayout.Typing(t.layout, t.text[0])
		t.text = t.text[1:]
		for _, chord := range chords {
			t.press(chord)
		}
	}
	e := t.events[0]
	t.events = t.events[1:]
	t.send(e.code, e.down)
	t.wait = e.wait - 1
}

// press plans a chord: the modifiers down, the key down and up, and the
// modifiers up in the reverse order
func (t *Typist) press(chord []string) {
	last := len(chord) - 1
	for i, name := range chord {
		wait := modifierFrames
		if i == last {
			wait = keyFrames
		}
		t.events = append(t.events, event{lisalayout.Codes[name], true, wait})
	}
	for i := last; i >= 0; i-- {
		wait := modifierFrames
		if i == 0 {
			wait = gapFrames
		}
		t.events = append(t.events, event{lisalayout.Codes[chord[i]], false, wait})
	}
}

func (t *Typist) send(code uint8, down bool) {
	t.k.KeyEvent(code, down)
	if down {
		t.held = append(t.held, code)
		return
	}
	for i, held := range t.held {
		if held == code {
			t.held = append(t.held[:i], t.held[i+1:]...)
			return
		}
	}
}

// Stop leaves the rest of the text, with no key down
func (t *Typist) Stop() {
	for len(t.held) > 0 {
		t.send(t.held[len(t.held)-1], false)
	}
	t.text, t.events, t.wait = nil, nil, 0
}
