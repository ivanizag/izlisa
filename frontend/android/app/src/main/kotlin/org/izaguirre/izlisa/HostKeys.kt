package org.izaguirre.izlisa

import android.view.KeyEvent

/**
 * The keys of a keyboard plugged in to the telephone, by the name izlisa has
 * for the one of the Lisa each is sent as. It is the pairing of the windowed
 * frontend: alt and meta are the Apple key and control is Option. Escape is
 * Clear, for the keyboards with no keypad.
 */
val hostKeys: Map<Int, String> = buildMap {
    for (i in 0..25) put(KeyEvent.KEYCODE_A + i, ('A' + i).toString())
    for (i in 0..9) {
        put(KeyEvent.KEYCODE_0 + i, i.toString())
        put(KeyEvent.KEYCODE_NUMPAD_0 + i, "Pad$i")
    }

    put(KeyEvent.KEYCODE_MINUS, "-")
    put(KeyEvent.KEYCODE_EQUALS, "=")
    put(KeyEvent.KEYCODE_LEFT_BRACKET, "[")
    put(KeyEvent.KEYCODE_RIGHT_BRACKET, "]")
    put(KeyEvent.KEYCODE_BACKSLASH, "\\")
    put(KeyEvent.KEYCODE_SEMICOLON, ";")
    put(KeyEvent.KEYCODE_APOSTROPHE, "'")
    put(KeyEvent.KEYCODE_GRAVE, "`")
    put(KeyEvent.KEYCODE_COMMA, ",")
    put(KeyEvent.KEYCODE_PERIOD, ".")
    put(KeyEvent.KEYCODE_SLASH, "/")

    put(KeyEvent.KEYCODE_SPACE, "Space")
    put(KeyEvent.KEYCODE_TAB, "Tab")
    put(KeyEvent.KEYCODE_ENTER, "Return")
    put(KeyEvent.KEYCODE_DEL, "Backspace")
    put(KeyEvent.KEYCODE_CAPS_LOCK, "AlphaLock")
    put(KeyEvent.KEYCODE_FORWARD_DEL, "Backspace")

    // The arrows of the Lisa are keys of its keypad, which with Shift are signs
    put(KeyEvent.KEYCODE_DPAD_LEFT, "Pad+")
    put(KeyEvent.KEYCODE_DPAD_RIGHT, "Pad*")
    put(KeyEvent.KEYCODE_DPAD_UP, "Pad/")
    put(KeyEvent.KEYCODE_DPAD_DOWN, "Pad,")

    put(KeyEvent.KEYCODE_NUMPAD_ENTER, "PadEnter")
    put(KeyEvent.KEYCODE_NUMPAD_DOT, "Pad.")
    put(KeyEvent.KEYCODE_NUMPAD_SUBTRACT, "Pad-")
    put(KeyEvent.KEYCODE_NUMPAD_ADD, "Pad+")
    put(KeyEvent.KEYCODE_NUMPAD_MULTIPLY, "Pad*")
    put(KeyEvent.KEYCODE_NUMPAD_DIVIDE, "Pad/")
    put(KeyEvent.KEYCODE_NUM_LOCK, "Clear")
    put(KeyEvent.KEYCODE_ESCAPE, "Clear")

    put(KeyEvent.KEYCODE_SHIFT_LEFT, "Shift")
    put(KeyEvent.KEYCODE_SHIFT_RIGHT, "Shift")
    put(KeyEvent.KEYCODE_CTRL_LEFT, "Option")
    put(KeyEvent.KEYCODE_CTRL_RIGHT, "Option")
    put(KeyEvent.KEYCODE_ALT_LEFT, "Apple")
    put(KeyEvent.KEYCODE_ALT_RIGHT, "Apple")
    put(KeyEvent.KEYCODE_META_LEFT, "Apple")
    put(KeyEvent.KEYCODE_META_RIGHT, "Apple")
}
