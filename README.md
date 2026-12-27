# izlisa

An Apple Lisa 2 emulator written in Go for macOS, Windows and Linux. Built on
[iz68000](https://github.com/ivanizag/iz68000).

![LisaCalc and LisaGraph](doc/activities/images/lisacalc/bars.png)

It runs the real boot ROM and the real software: the Lisa 2/5 with its
processor, memory management unit, video and sound, the keyboard and the mouse
with the clock and the parameter memory, the Sony diskette drive, and ProFile
hard disks, on the built-in parallel port and on Apple's 2-port parallel card
in the expansion slots; the Lisa 2/10, with its Widget hard disk inside; and
the Macintosh XL, a 2/10 with the boot ROM 3A and square pixels, running
MacWorks XL.
The serial ports talk to files or to the network, and an ImageWriter on a
serial or parallel port turns what the Lisa prints into images. The Lisa Office
System, the Workshop, BASIC-Plus, Xenix, LisaTest and CP/M-68K run on it.

To find out what using a Lisa was like, start with
[Things to do with a Lisa](doc/activities/README.md): step by step pages for
the Office System and its tools, programming in Pascal and BASIC, Xenix,
CP/M-68K and the Macintosh XL, each with the disks it needs.

The development was assisted by Claude Code, based on the architecture of my
previous emulator [izmac](https://github.com/ivanizag/izmac).

## Installing

No installation required. [Download](https://github.com/ivanizag/izlisa/releases)
the archive for Linux, Windows or macOS and run `izlisa`, the executable inside.
The releases after 0.4.0 have another beside it, `lisainfo`, which
[lists what is on a Lisa disk](doc/activities/lisainfo.md).

The releases after 0.5.0 also have `izlisa-desktop`, on a Mac `izlisa.app`, an application with menus,
full screen, several Lisas and the software to download, for which no command
line is needed. Its [page](frontend/lisafyne/README.md) has the details.

On macOS `izlisa` can also be installed with homebrew:

```bash
brew install ivanizag/tap/izlisa
```

The programs tell their version with `-version`, and the applications in their
about.

For Android, download `izlisa-android.apk`, in the releases after 0.5.0, and open
it on the telephone. Its [page](frontend/android/README.md) has the details.

## Running it

izlisa downloads the boot ROM the first time, and starts with a ProFile, a
blank 10 MB one if the file doesn't exist yet. To install the Lisa Office System
3.1 on it, start it with the first of the
[Office System diskettes](https://bitsavers.org/bits/Apple/Lisa/office_3.x/):

```bash
izlisa -profile lisa.dc42 Office_System_1.dc42 Office_System_2.dc42 \
  Office_System_3.dc42 Office_System_4.dc42 Office_System_5.dc42 Office_System_1.dc42
```

The diskettes after the first wait their turn: each goes in when the Lisa
ejects the one before, in the order given, and the terminal says which went
in. Dropping a diskette on the window instead forgets the ones still waiting.
[Installing the Office System](doc/activities/installing.md) walks through it,
and through the one setting to change afterwards, the disk to start up from.
Then use it with just the ProFile:

```bash
izlisa -profile lisa.dc42
```

or just `izlisa lisa.dc42`: izlisa tells diskettes, hard disks and boot ROMs
apart by what is in the files, and sets up the machine for them. For a Lisa
2/10, with the hard disk inside, it is `-widget lisa.dc42` in place of
`-profile lisa.dc42`. Macintosh disks make it a Macintosh XL running MacWorks
XL, as in [MacPaint on the Macintosh XL](doc/activities/macpaint.md):

```bash
izlisa MacWorksXL_3.0_May1985.dc42 Paint_2.dsk
```

See [the options](doc/options.md#the-files) for all of it.

Click the window to use the mouse, and right click to give it back. Alt is the
Apple key, and diskette images go in by dropping them on the window.

## The manual

| | |
|---|---|
| [Things to do with a Lisa](doc/activities/README.md) | step by step: installing the Office System, its tools, LisaGuide, printing, the Workshop, BASIC, EhBASIC, Xenix, CP/M-68K, the Macintosh XL and LisaTest |
| [Keyboard, mouse and window](doc/controls.md) | driving the Lisa and driving the emulator |
| [The application for the desktop](frontend/lisafyne/README.md) | several Lisas and their disks, with menus instead of options |
| [Command line options](doc/options.md) | disks, memory, serial ports, expansion cards and printers |
| [The headless frontend](doc/headless.md) | running without a window, and scripting the Lisa |
| [Documentation about the Lisa](doc/documentation.md) | the manuals, schematics and source code to read |

## Building it

You need [Go](https://go.dev/dl/) 1.26 or newer:

```bash
go run ./frontend/lisaebiten -profile lisa.dc42
(cd frontend/lisafyne && go run .)   # the application for the desktop
```

[`doc/plan.md`](doc/plan.md) has the hardware notes and the design decisions
behind the emulator.

## Testing it

```bash
go test ./...
IZLISA_ACTIVITY_SCREENSHOTS=1 go test ./activities   # the activities, in minutes
```

The second line makes the pictures of the [activities](doc/activities/README.md)
in `build/activities/images`: each activity is a test that installs and drives
the software as its page says. It downloads the disk images from Bitsavers the
first time and keeps them in `build/cache`.

## Driving it from a program

izlisa is a Go package as well as an emulator. A program makes a machine with
`izlisa.NewLisa`, runs it a frame at a time with `RunFrames`, and reads what it
shows with `Screen`. The [`operator`](operator) package is someone sitting at
it, with the mouse and the keyboard: it clicks, drags, chooses from menus,
types, and feeds diskettes as the Lisa asks for them. The
[`activities`](activities) package uses it to make the pictures of the
activities, with an `Album` of screenshots.

## References

- [Lisa Hardware Manual](https://bitsavers.org/pdf/apple/lisa/), Apple, 1983
- The boot ROM listing and the
  [Lisa Boot ROM Manual](https://bitsavers.org/pdf/apple/lisa/Lisa_Boot_ROM_Manual_V1.3_Feb84.pdf)
- [LisaEm](https://github.com/arcanebyte/lisaem), read for the facts the
  manuals leave out, such as the ProFile's replies
- The [Widget Firmware Specification](https://bitsavers.org/pdf/apple/disk/widget/)
  and the source of the Widget's firmware, for the 2/10's hard disk

While running, izlisa optionally fetches from [Bitsavers](https://bitsavers.org/bits/Apple/Lisa/):
- The boot ROM revision H, from `firmware/`
- The ROM of the 2-port parallel card, 341-0193-A, when a card is in a slot
