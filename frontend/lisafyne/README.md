# izlisa for the desktop

An application for Linux, Windows and macOS with everything at hand: your
Lisas, each with its settings, the software to download, menus and full screen.
It is `izlisa-desktop` in the releases, `izlisa.app` on a Mac, beside `izlisa`,
which is one Lisa in a window told everything on the command line.

## Beginning

*New Lisa* offers a **Blank Lisa**, which has no disks and opens its settings to
choose everything, and three proposed configurations, which ask where to save
their disks and are turned on at once:

- **The Office System, ready to use**: a hard disk with it installed.
- **Install the Office System**, from its diskettes, as in 1984.
- **A Macintosh XL with MacWorks**, up to the Finder.

The boot ROMs and the software are downloaded from where they are archived,
mostly Bitsavers. Nothing of Apple comes with izlisa.

## The Lisas

The window has the list of them. Turned on, a Lisa takes the window, and the
list is back when it is off. For two at once open another window, with *File,
New window*, which is izlisa run again.

- **Turn off** presses its power switch, and the Office System saves the work
  first. **Pull the plug** stops it at once.
- **Closing the window** turns the Lisa off, and izlisa ends when it is.
  Closing it again does not wait. The Macintosh XL does not save by itself, so
  it asks first. Control-C on the terminal is the same, once or twice.

The bar over the screen has what is used most, each with its name while the
mouse is on it. The light by the diskette is green when the drive is in use, and
there is a red one for each hard disk, with its name too. In full screen only
the lights are left, on a corner, and Esc leaves it.

The pointer of the Lisa follows the mouse. With *Lisa, Capture the mouse*, a click
on the screen gives the mouse to the Lisa instead, and a right click gives it
back, as in the simple izlisa: it is for a system whose pointer does not follow
well. It is for all the Lisas, and stays so.

What is changed in the settings of a Lisa that is on is used when it restarts,
but for its name and its speed.

## The disks

They are files of yours, wherever you have them, and **the Lisa writes on them**:
make a copy of the ones to keep as they are. A disk is written when it is
ejected, when the Lisa is turned off, and about once a minute if it is not busy.

- In the settings, each disk is chosen from a file, made blank or downloaded.
  What is made or downloaded asks where to save it.
- Those in a zip or a 7z are taken out of it first, to a folder you choose.
- If a file is not where it was, the Lisa asks for it.
- A disk is only of one Lisa at a time. With another izlisa using it, the simple
  one too, it says so.
- *File, Look inside a disk* shows what the disk has on the
  Desktop, and the system files the Lisa stores it in.

## Keys

With a Lisa on, Alt or Super is the Apple key and Control is Option.

| Key | |
|---|---|
| F1 | turn off |
| F2 | insert a diskette. Dropping an image on the window does it too |
| F4 | settings |
| F5 | full speed, and back. The Lisa does not beep then |
| F8 | type the text of the clipboard of the computer; again, or Esc, stops it |
| Shift F8 | copy from the Clipboard of the Lisa: after Copy, click on its desktop first |
| F9 | the keyboard of the Lisa, to click on |
| F11 | full screen, and back. On a Mac, Control-Command-F, as F11 is of the system |
| Esc | leave the full screen |
| F12 | save a screenshot, in the folder of the pictures |
| Pause | stop the Lisa, and go on |

In the list, with Command in place of Control on a Mac: Control-N makes a Lisa,
Control-Shift-N opens another window, Control-D downloads software, Control-O
looks inside a disk, Control-P shows the printed pages and Control-Q quits.

In a dialog Escape cancels, and Return does what the blue button says. Tab goes
through the buttons: what loses something has no key of its own.

## The files

The settings of the Lisas, their parameter memories, the boot ROMs and the printed
pages are in `~/.local/share/izlisa` on Linux, `%AppData%\izlisa` on Windows and
`~/Library/Application Support/izlisa` on macOS. `izlisa-desktop -folder other`
uses another folder. The disks are where you put them.

On Linux the dialogs to choose files are the ones of the system if `zenity` is
installed, and plainer ones if not. On a Wayland desktop with XWayland the
windows go through it.

## Building it

It is a Go module of its own, for the emulator not to depend on
[Fyne](https://fyne.io), its toolkit. It needs a C compiler and, on Linux, the
libraries that the [workflow](../../.github/workflows/go.yml) installs.

```bash
cd frontend/lisafyne
go run .
go test ./...
go generate .    # licences.json, when the libraries change
```

- `library` has the Lisas, the disks and what can be done with them, with no
  windows.
- The rest is the window: `list.go` the Lisas, `lisa.go` and `screen.go` the one
  that is on, `settings.go`, `look.go` the contents of a disk, `pages.go` what is
  printed, and `dialogs.go`, with their keys in `box.go`.
- [`frontend/shared/claim`](../shared/claim) keeps a disk to one izlisa.
- [`frontend/shared/bridge`](../shared/bridge) runs the machine and has the software to
  download, for this and for the [application for Android](../android/README.md).
