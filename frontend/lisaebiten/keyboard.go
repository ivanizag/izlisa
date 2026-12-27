package main

import (
	"github.com/ivanizag/izlisa"
	"github.com/ivanizag/izlisa/frontend/shared/lisalayout"

	"github.com/hajimehoshi/ebiten/v2"
)

/*
The keys of the host as keys of the Lisa's US keyboard, by the names of
lisalayout, which has their keycodes. A keycode is where the key is, not what
it prints: the Lisa does that.

The key of an ISO keyboard left of Z is the < > of the Lisa's European
keyboard, and the one left of Return the European keyboard's backslash key,
next to its Return too.

The Lisa's Apple key is reached with Alt or the Super key, and Option with
Control. Caps lock is the Alpha Lock key, which locks on the Lisa: it goes down
on one press and up on the next.
*/
var lisaKeys = map[ebiten.Key]string{
	// The numeric keypad
	ebiten.KeyNumLock:        "Clear",
	ebiten.KeyNumpadSubtract: "Pad-",
	ebiten.KeyNumpadAdd:      "Pad+",
	ebiten.KeyNumpadMultiply: "Pad*",
	ebiten.KeyNumpad7:        "Pad7",
	ebiten.KeyNumpad8:        "Pad8",
	ebiten.KeyNumpad9:        "Pad9",
	ebiten.KeyNumpadDivide:   "Pad/",
	ebiten.KeyNumpad4:        "Pad4",
	ebiten.KeyNumpad5:        "Pad5",
	ebiten.KeyNumpad6:        "Pad6",
	ebiten.KeyNumpadDecimal:  "Pad.",
	ebiten.KeyNumpad2:        "Pad2",
	ebiten.KeyNumpad3:        "Pad3",
	ebiten.KeyNumpadEnter:    "PadEnter",
	ebiten.KeyNumpad0:        "Pad0",
	ebiten.KeyNumpad1:        "Pad1",

	ebiten.KeyMinus:         "-",
	ebiten.KeyEqual:         "=",
	ebiten.KeyBackslash:     "\\",
	ebiten.KeyP:             "P",
	ebiten.KeyBackspace:     "Backspace",
	ebiten.KeyEnter:         "Return",
	ebiten.KeySlash:         "/",
	ebiten.Key9:             "9",
	ebiten.Key0:             "0",
	ebiten.KeyU:             "U",
	ebiten.KeyI:             "I",
	ebiten.KeyJ:             "J",
	ebiten.KeyK:             "K",
	ebiten.KeyBracketLeft:   "[",
	ebiten.KeyBracketRight:  "]",
	ebiten.KeyM:             "M",
	ebiten.KeyL:             "L",
	ebiten.KeySemicolon:     ";",
	ebiten.KeyQuote:         "'",
	ebiten.KeySpace:         "Space",
	ebiten.KeyComma:         ",",
	ebiten.KeyPeriod:        ".",
	ebiten.KeyO:             "O",
	ebiten.KeyE:             "E",
	ebiten.Key6:             "6",
	ebiten.Key7:             "7",
	ebiten.Key8:             "8",
	ebiten.Key5:             "5",
	ebiten.KeyR:             "R",
	ebiten.KeyT:             "T",
	ebiten.KeyY:             "Y",
	ebiten.KeyControlLeft:   "Option",
	ebiten.KeyControlRight:  "Option",
	ebiten.KeyF:             "F",
	ebiten.KeyG:             "G",
	ebiten.KeyH:             "H",
	ebiten.KeyV:             "V",
	ebiten.KeyC:             "C",
	ebiten.KeyB:             "B",
	ebiten.KeyN:             "N",
	ebiten.KeyA:             "A",
	ebiten.Key2:             "2",
	ebiten.Key3:             "3",
	ebiten.Key4:             "4",
	ebiten.Key1:             "1",
	ebiten.KeyQ:             "Q",
	ebiten.KeyS:             "S",
	ebiten.KeyW:             "W",
	ebiten.KeyTab:           "Tab",
	ebiten.KeyZ:             "Z",
	ebiten.KeyX:             "X",
	ebiten.KeyD:             "D",
	ebiten.KeyBackquote:     "`",
	ebiten.KeyIntlBackslash: "<>",
	ebiten.KeyShiftLeft:     "Shift",
	ebiten.KeyShiftRight:    "Shift",
	ebiten.KeyAltLeft:       "Apple",
	ebiten.KeyAltRight:      "Apple",
	ebiten.KeyMetaLeft:      "Apple",
	ebiten.KeyMetaRight:     "Apple",
}

type ebitenKeyboard struct {
	l *izlisa.Lisa

	// down is what the Lisa was told of each of its keys: two keys of the
	// host can be the same key of the Lisa, the shifts for one
	down map[uint8]bool

	alphaLock bool
	capsDown  bool
}

func newEbitenKeyboard(l *izlisa.Lisa) *ebitenKeyboard {
	return &ebitenKeyboard{l: l, down: map[uint8]bool{}}
}

func (k *ebitenKeyboard) update() {
	pressed := map[uint8]bool{}
	if ebiten.IsFocused() {
		for key, name := range lisaKeys {
			if ebiten.IsKeyPressed(key) {
				pressed[lisalayout.Codes[name]] = true
			}
		}
	}
	for code, down := range k.down {
		if down && !pressed[code] {
			k.l.KeyEvent(code, false)
			k.down[code] = false
		}
	}
	for code := range pressed {
		if !k.down[code] {
			k.l.KeyEvent(code, true)
			k.down[code] = true
		}
	}

	// Alpha Lock stays down until pressed again
	caps := ebiten.IsFocused() && ebiten.IsKeyPressed(ebiten.KeyCapsLock)
	if caps && !k.capsDown {
		k.toggleAlphaLock()
	}
	k.capsDown = caps
}

// releaseAll lets go of every key, and of Alpha Lock if it is locked
func (k *ebitenKeyboard) releaseAll() {
	for code, down := range k.down {
		if down {
			k.l.KeyEvent(code, false)
			k.down[code] = false
		}
	}
	if k.alphaLock {
		k.toggleAlphaLock()
	}
}

// toggleAlphaLock puts the Alpha Lock key down, or up if it is down
func (k *ebitenKeyboard) toggleAlphaLock() {
	k.alphaLock = !k.alphaLock
	k.l.KeyEvent(lisalayout.Codes["AlphaLock"], k.alphaLock)
}

// held are the keycodes the keyboard of the host is holding down, Alpha
// Lock included while it is locked
func (k *ebitenKeyboard) held() map[uint8]bool {
	held := map[uint8]bool{lisalayout.Codes["AlphaLock"]: k.alphaLock}
	for code, down := range k.down {
		held[code] = down
	}
	return held
}
