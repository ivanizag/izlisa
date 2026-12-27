# izlisa for the desktop

An application for Linux, Windows and macOS with everything at hand: several
Lisas, each with its settings and its disks, the software to download, menus and
full screen. It is `izlisa-desktop` in the releases, `izlisa.app` on a Mac, beside `izlisa`, which is
one Lisa in a window told everything on the command line.

## Beginning

*New Lisa* offers a **Blank Lisa**, which has no disks and opens its settings to
choose everything, and three proposed configurations, which are turned on at once:

- **The Office System, ready to use**: a hard disk with it installed.
- **Install the Office System**, from its diskettes, as in 1984.
- **A Macintosh XL with MacWorks**, up to the Finder.

The boot ROMs and the software are downloaded from where they are archived,
mostly Bitsavers. Nothing of Apple comes with izlisa.

## The Lisas

Each has a window of its own, and several can be on at once, as long as they do
not share a disk.

- **Closing its window** leaves the Lisa where it is, and so does quitting. It
  goes on from there the next time. If its disks or its settings have changed
  meanwhile, it asks whether to go on as it was or to start afresh.
- **Turn off** presses its power switch, and the Office System saves the work
  first. **Pull the plug** stops it at once.
- **It is saved about once a minute** while it is on, disks and all, when it is
  not busy. If the computer or izlisa stop suddenly, it goes on from there.

What is changed in the settings of a Lisa that is on is used when it restarts,
but for its name and its speed.

## Keys

In the window of a Lisa, Alt or Super is the Apple key and Control is Option.

| Key | |
|---|---|
| F1 | turn off |
| F2 | insert a diskette. Dropping an image on the window does it too |
| F3 | all the Lisas and disks |
| F4 | settings |
| F5 | full speed, and back. The Lisa does not beep then |
| F8 | type the text of the clipboard of the computer; again, or Esc, stops it |
| Shift F8 | copy from the Clipboard of the Lisa: after Copy, click on its desktop first |
| F9 | the keyboard of the Lisa, to click on |
| F11 | full screen, and back |
| F12 | save a screenshot, in the folder of the pictures |
| Pause | stop the Lisa, and go on |

In the window with all of them, with Command in place of Control on a Mac:
Control-N makes a Lisa, Control-O adds disk images, Control-Shift-N makes an
empty disk, Control-D downloads software, Control-1 to 3 go to each page,
Control-W closes the window and Control-Q quits.

In a dialog Escape cancels, and Return does what the blue button says. Tab goes
through the buttons: what loses something has no key of its own.

## The files

They are in `~/.local/share/izlisa` on Linux, `%AppData%\izlisa` on Windows and
`~/Library/Application Support/izlisa` on macOS. *File, Open the folder of the
disks* shows them. `izlisa-desktop -folder other` uses another one. The disks are copies:
the images added are never written to. *Export a copy* takes one out, with what
the Lisa saved on it.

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

- `library` has the Lisas and the disks and what can be done with them, with no
  windows.
- The rest is the windows: `home.go` the one with everything, `lisa.go` and
  `screen.go` that of a Lisa, `settings.go`, and `dialogs.go`, with their keys in
  `box.go`.
- [`frontend/shared/bridge`](../shared/bridge) runs the machine and has the software to
  download, for this and for the [application for Android](../android/README.md).
