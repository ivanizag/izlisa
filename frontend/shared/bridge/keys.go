package bridge

import "github.com/ivanizag/izlisa/frontend/shared/lisalayout"

// Key is a key of the keyboard, for the application to draw and to touch: its
// name for PutKey, and where it is, in units of the width of a letter key
type Key struct {
	Name string

	X, Y, W, H float64
}

// KeyCount is how many keys the keyboard has
func (m *Machine) KeyCount() int {
	return len(m.keys)
}

// Key is one of them, from 0
func (m *Machine) Key(index int) *Key {
	if index < 0 || index >= len(m.keys) {
		return nil
	}
	key := m.keys[index]
	part := key.Parts[len(key.Parts)-1]
	return &Key{Name: key.Name, X: part.X, Y: part.Y, W: part.W, H: part.H}
}

// KeyLabel is what a key says, which is what it types with those down
func (m *Machine) KeyLabel(index int, shift bool, alphaLock bool, option bool) string {
	if index < 0 || index >= len(m.keys) {
		return ""
	}
	return m.keys[index].Typed(shift, alphaLock, option)
}

// MainWidth is the width of the keyboard without the keypad, in the units of
// Key: a narrow screen has room for no more
func MainWidth() float64 {
	return lisalayout.MainWidth
}

// KeyRows is how many rows of keys there are
func KeyRows() int {
	return lisalayout.Rows
}
