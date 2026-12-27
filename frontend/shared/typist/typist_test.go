package typist

import (
	"fmt"
	"strings"
	"testing"

	"github.com/ivanizag/izlisa/frontend/shared/lisalayout"
)

// recorder writes down the keys, +A for down and -A for up
type recorder struct {
	keys []string
	down map[uint8]bool
	// waiting are the keys not read yet, one read every slow frames, or
	// never if it is negative; 0 is a system that doesn't tell
	waiting, slow, frames int
	most                  int
}

func (r *recorder) KeysWaiting() (int, bool) { return r.waiting, r.slow != 0 }

func (r *recorder) frame() {
	r.frames++
	if r.slow > 0 && r.frames%r.slow == 0 && r.waiting > 0 {
		r.waiting--
	}
}

func (r *recorder) KeyEvent(code uint8, down bool) {
	if r.down == nil {
		r.down = map[uint8]bool{}
	}
	sign := "-"
	if down {
		sign = "+"
	}
	r.down[code] = down
	name := fmt.Sprintf("%02x", code)
	for _, n := range []string{"A", "B", "E", "Shift", "Option", "Return", "Space", ".", "'"} {
		if lisalayout.Codes[n] == code {
			name = n
		}
	}
	r.keys = append(r.keys, sign+name)
	if down && r.slow != 0 {
		r.waiting++
		r.most = max(r.most, r.waiting)
	}
}

func typeAll(t *testing.T, ty *Typist) int {
	t.Helper()
	for frames := 0; frames < 10000; frames++ {
		if ty.Left() == 0 {
			return frames
		}
		ty.Frame()
		ty.k.(*recorder).frame()
	}
	t.Fatal("the typist never ends")
	return 0
}

func TestTypes(t *testing.T) {
	for _, c := range []struct{ layout, text, want string }{
		{"us", "aB", "+A -A +Shift +B -B -Shift"},
		{"us", "a\r\nb\rb", "+A -A +Return -Return +B -B +Return -Return +B -B"},
		// An accent first, and then its letter
		{"us", "é", "+Option +E -E -Option +E -E"},
		{"us", "", ""},
	} {
		r := &recorder{}
		ty, missing := New(r, c.layout, c.text)
		if len(missing) > 0 {
			t.Errorf("%q: missing %q", c.text, missing)
		}
		typeAll(t, ty)
		if got := strings.Join(r.keys, " "); got != c.want {
			t.Errorf("%q: got %v, want %v", c.text, got, c.want)
		}
	}
}

func TestPace(t *testing.T) {
	ty, _ := New(&recorder{}, "us", "aaaaaaaaaa")
	if got, want := typeAll(t, ty), 10*(keyFrames+gapFrames); got != want {
		t.Errorf("%v frames, want %v", got, want)
	}
}

// A Lisa that falls behind is waited for, but not for ever
func TestWaits(t *testing.T) {
	r := &recorder{slow: 20}
	ty, _ := New(r, "us", strings.Repeat("a", 100))
	typeAll(t, ty)
	if r.most > waitingKeys {
		t.Errorf("%v keys waiting", r.most)
	}
	ty, _ = New(&recorder{slow: -1}, "us", strings.Repeat("a", waitingKeys+2))
	if got := typeAll(t, ty); got < 2*patienceFrames || got > 3*patienceFrames {
		t.Errorf("%v frames for a Lisa that hangs", got)
	}
}

// What no key types is left out and told, once, and typographic marks are
// typed as a typewriter's
func TestMissing(t *testing.T) {
	r := &recorder{}
	ty, missing := New(r, "us", "a日日\u200bb…")
	if string(missing) != "日" {
		t.Errorf("missing %q", string(missing))
	}
	typeAll(t, ty)
	got := strings.Join(r.keys, " ")
	if !strings.HasPrefix(got, "+A -A +B -B") {
		t.Errorf("got %v", got)
	}
	for layout := range map[string]bool{"us": true, "es": true, "de": true, "fr": true} {
		if _, missing := New(r, layout, "‘’“”–—…\u00a0"); len(missing) > 0 {
			t.Errorf("%v: missing %q", layout, string(missing))
		}
	}
}

func TestStop(t *testing.T) {
	r := &recorder{}
	ty, _ := New(r, "us", "AAAA")
	for i := 0; i < modifierFrames+1; i++ {
		ty.Frame()
	}
	if !r.down[lisalayout.Codes["Shift"]] || !r.down[lisalayout.Codes["A"]] {
		t.Fatalf("not in the middle of a chord: %v", r.keys)
	}
	ty.Stop()
	for code, down := range r.down {
		if down {
			t.Errorf("key %02x left down", code)
		}
	}
	if ty.Left() != 0 {
		t.Errorf("%v left", ty.Left())
	}
	n := len(r.keys)
	ty.Frame()
	if len(r.keys) != n {
		t.Error("it types after Stop")
	}
}
