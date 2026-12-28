# Keyboard, mouse and window

## The Lisa

The window draws each pixel of the Lisa as 2 by 3, which is how its screen
looked: the Lisa's pixels are taller than they are wide.

- **The mouse**: click the window and the Lisa's pointer follows the mouse.
  Right click gives the mouse back. With `-mouse follow` there is nothing to
  click: the Lisa's pointer goes where the computer's is on the screen.
- **The keyboard** is mapped by position, so the keys are where the Lisa had
  them:

  | Host | Lisa |
  |---|---|
  | Alt or Super | Apple (⌘) |
  | Control | Option |
  | Caps Lock | Alpha Lock, which locks, as the Lisa's |
  | the key left of Z, on ISO keyboards | `<` `>` of the European keyboards, see [`-keyboard`](options.md#the-keyboard) |

- **Diskettes**: drop a diskette image on the window to insert it. The Lisa
  ejects it itself, as the real one did: there is no eject button. The drive
  must be empty. A diskette dropped in takes over from the ones the command
  line queued: they are forgotten.

## The emulator

| Key | |
|---|---|
| F1 | the power switch |
| Ctrl-F2 | reset |
| F5 | full speed, and back |
| F8 | type the text of the computer's clipboard on the Lisa, see below; again, or Esc, stops it |
| Shift-F8 | copy the text of the Clipboard of the Office System to the computer's, see below |
| F9 | the Lisa's keyboard under the screen, to click its keys |
| F12 | save the screen as a PNG |
| Pause | stop the Lisa, and go on |

The title bar shows the speed in MHz: 5.09 is a real Lisa.

**The lights** on the bottom left of the screen are the disks in use: green for
the floppy and, on its right, red for the hard disks, the ProFiles or the
Widget. They show only while there is something to tell, and are not in the
screens saved with F12. `-noleds` leaves them out.

**The memory test** that the boot ROM runs at every start, some 20 seconds of
a real Lisa with 1 MB, runs at full speed, and so does the shutdown for a
closed window and the typing of a paste, below. `-noaccel` keeps them at the
speed of a Lisa.

**Pasting text**: F8 takes the text of the computer's clipboard and types it on
the Lisa's keyboard, where the insertion point is. As it only presses keys, it
works on anything that is typed on: LisaWrite, the editor of the Workshop or
the shell of Xenix. It types on the keyboard of
[`-keyboard`](options.md#the-keyboard), so the Lisa has to have that one. Only
the text goes, with no fonts or styles. Curly quotes and long dashes become
plain ones on a keyboard that lacks them, and the terminal says which other
characters no key types: they are left out. Meanwhile the emulator runs at full
speed, unless `-noaccel`, the keyboard of the computer does nothing, and Alpha
Lock is let go. It doesn't use the Clipboard of the Office System.
After some 25,000 characters typed on the same document, LisaWrite loses one now
and then: paste a very long text in parts, on several documents.
Outside the Office System, the characters typed with Option, such as accented
letters or curly quotes, can come out as others.

**Copying text from the Lisa**: Shift-F8 takes the text of the Clipboard of the
Office System to the computer's clipboard. The tools only leave it there as text
when their window is left, so after Copy or Cut click on the desktop, or on
another window, and then press Shift-F8. The title says how many characters were
copied, or that there was nothing to copy, and the terminal why. It is read from
the memory and the disk of the Lisa, so nothing changes there. Only text is
copied, with no fonts, styles or pictures, and only from the Office System. On
Linux, the text is in the clipboard while izlisa runs.

On the keyboard under the screen, Shift, Option and Apple stay down until the
next key is clicked, and Alpha Lock locks. The keys show what they type on the
keyboard of [`-keyboard`](options.md#the-keyboard), with Shift, Alpha Lock and
Option, held there or on the keyboard of the computer: the letters small, or
capital with Shift or Alpha Lock, and the other characters with Shift and
Option. A key that shows an accent alone types it on the next letter, as
Option-E and then E types é.

**Closing the window** presses the power switch, so the Office System can save
its work and switch off. Meanwhile the emulator runs at full speed and the
screen dims, and the window closes when it has. Closing it again stops it at
once, and the Office System will then say that the disk was in use when
the Lisa failed. Disk images are written back when izlisa stops. Control-C on
the terminal is the same as closing the window, once or twice.
