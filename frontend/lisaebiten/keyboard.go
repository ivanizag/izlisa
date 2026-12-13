package main

import (
	"github.com/ivanizag/izlisa"

	"github.com/hajimehoshi/ebiten/v2"
)

/*
The keys of the host as keys of the Lisa's US keyboard. The keycodes are the
boot ROM's, from its table of keycodes to ASCII (AsciiTable, ROM H $38BC), and
are where the key is, not what it prints: the Lisa does that.

The Lisa's Apple key is reached with Alt or the Super key, and Option with
Control. Caps lock is the Alpha Lock key, which locks on the Lisa: it goes down
on one press and up on the next.
*/
var lisaKeys = map[ebiten.Key]uint8{
	// The numeric keypad
	ebiten.KeyNumLock:        0x20, // Clear
	ebiten.KeyNumpadSubtract: 0x21,
	ebiten.KeyNumpadAdd:      0x22,
	ebiten.KeyNumpadMultiply: 0x23,
	ebiten.KeyNumpad7:        0x24,
	ebiten.KeyNumpad8:        0x25,
	ebiten.KeyNumpad9:        0x26,
	ebiten.KeyNumpadDivide:   0x27,
	ebiten.KeyNumpad4:        0x28,
	ebiten.KeyNumpad5:        0x29,
	ebiten.KeyNumpad6:        0x2a,
	ebiten.KeyNumpadDecimal:  0x2c,
	ebiten.KeyNumpad2:        0x2d,
	ebiten.KeyNumpad3:        0x2e,
	ebiten.KeyNumpadEnter:    0x2f,
	ebiten.KeyNumpad0:        0x49,
	ebiten.KeyNumpad1:        0x4d,

	ebiten.KeyMinus:        0x40,
	ebiten.KeyEqual:        0x41,
	ebiten.KeyBackslash:    0x42,
	ebiten.KeyP:            0x44,
	ebiten.KeyBackspace:    0x45,
	ebiten.KeyEnter:        0x48, // Return
	ebiten.KeySlash:        0x4c,
	ebiten.Key9:            0x50,
	ebiten.Key0:            0x51,
	ebiten.KeyU:            0x52,
	ebiten.KeyI:            0x53,
	ebiten.KeyJ:            0x54,
	ebiten.KeyK:            0x55,
	ebiten.KeyBracketLeft:  0x56,
	ebiten.KeyBracketRight: 0x57,
	ebiten.KeyM:            0x58,
	ebiten.KeyL:            0x59,
	ebiten.KeySemicolon:    0x5a,
	ebiten.KeyQuote:        0x5b,
	ebiten.KeySpace:        0x5c,
	ebiten.KeyComma:        0x5d,
	ebiten.KeyPeriod:       0x5e,
	ebiten.KeyO:            0x5f,
	ebiten.KeyE:            0x60,
	ebiten.Key6:            0x61,
	ebiten.Key7:            0x62,
	ebiten.Key8:            0x63,
	ebiten.Key5:            0x64,
	ebiten.KeyR:            0x65,
	ebiten.KeyT:            0x66,
	ebiten.KeyY:            0x67,
	ebiten.KeyControlLeft:  0x68, // Option
	ebiten.KeyControlRight: 0x68,
	ebiten.KeyF:            0x69,
	ebiten.KeyG:            0x6a,
	ebiten.KeyH:            0x6b,
	ebiten.KeyV:            0x6c,
	ebiten.KeyC:            0x6d,
	ebiten.KeyB:            0x6e,
	ebiten.KeyN:            0x6f,
	ebiten.KeyA:            0x70,
	ebiten.Key2:            0x71,
	ebiten.Key3:            0x72,
	ebiten.Key4:            0x73,
	ebiten.Key1:            0x74,
	ebiten.KeyQ:            0x75,
	ebiten.KeyS:            0x76,
	ebiten.KeyW:            0x77,
	ebiten.KeyTab:          0x78,
	ebiten.KeyZ:            0x79,
	ebiten.KeyX:            0x7a,
	ebiten.KeyD:            0x7b,
	ebiten.KeyBackquote:    0x7c,
	ebiten.KeyShiftLeft:    0x7e,
	ebiten.KeyShiftRight:   0x7e,
	ebiten.KeyAltLeft:      0x7f, // the Apple key
	ebiten.KeyAltRight:     0x7f,
	ebiten.KeyMetaLeft:     0x7f,
	ebiten.KeyMetaRight:    0x7f,
}

const alphaLockKey = 0x7d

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
		for key, code := range lisaKeys {
			if ebiten.IsKeyPressed(key) {
				pressed[code] = true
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
		k.alphaLock = !k.alphaLock
		k.l.KeyEvent(alphaLockKey, k.alphaLock)
	}
	k.capsDown = caps
}
