# Keyboard, mouse and window

## The Lisa

The window draws each pixel of the Lisa as 2 by 3, which is how its screen
looked: the Lisa's pixels are taller than they are wide.

- **The mouse**: click the window and the Lisa's pointer follows the mouse.
  Right click gives the mouse back.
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
closed window, below. `-noaccel` keeps both at the speed of a Lisa.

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
the Lisa failed. Disk images are written back when izlisa stops.
