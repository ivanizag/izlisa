# Things to do with a Lisa

[Back to the README](../../README.md)

izlisa runs the real boot ROM and the real software of the Lisa 2, so it is a
way of finding out first hand what using one was like in 1984: a desktop of
documents rather than programs, stationery pads to tear sheets off, and seven
tools that worked together on one screen. Each page here takes one thing a
Lisa user did and walks through it, step by step, with the command to start
izlisa for it and what you will see on the way.

Each page says what it needs and where it comes from. izlisa downloads the
boot ROM by itself; the disks come from
[Bitsavers](https://bitsavers.org/bits/Apple/Lisa/), the Internet Archive
and the releases of the projects that made them.

## With the desktop and the Android applications

The commands in these pages are for `izlisa`, the one started from the command
line. With `izlisa-desktop` and on Android there is nothing to type: make a Lisa,
and give it in its settings what the command says.

| In the command | In the applications |
|---|---|
| `-profile FILE`, `-widget FILE` | the first of the *Hard disks*. A new one is made blank there |
| `-slot1 profile:FILE` and the like | another of the *Hard disks* |
| a diskette, `FILE.dc42` | the *Diskette*, and the second one the *Next diskette*. With the Lisa on, insert it from its menu |
| "drop it on the window" | the same on the desktop; on Android, insert it from the menu |
| `-model 2/10`, `-model xl` | the *Model* |
| `-keyboard NAME` | the *Keyboard* |
| `-serial NUMBER` | the *Serial number* |
| `-serialB imagewriter` | the *Printer*. The pages are in *Printed pages* |

Many of the disks are in *Download software*, ready to use. The options that are
not in the table have nothing like them in the applications.

Each section below has a page of its own with a picture of each activity
and a few lines on it.

## [Getting started](sections/getting-started.md)

- [Installing the Office System](installing.md): a blank ProFile, the five diskettes of the installer, and the disk to start up from
- [Learning the Lisa with LisaGuide](lisaguide.md): the diskette that taught the Lisa, the mouse and the menus exercise by exercise
- [First steps on the desktop](first-steps.md): the Disk, the Clock and the Calculator, stationery pads, Set Aside and switching off

## [The Office System](sections/office-system.md)

- [A letter in LisaWrite](lisawrite.md): a tool installed from its diskette, and a letter with its heading large, bold and centred
- [A budget in LisaCalc, drawn by LisaGraph](lisacalc.md): a budget with a formula, drawn as bars and as a pie, and the copy protection
- [A diagram in LisaDraw](lisadraw.md): boxes, an oval, lines, a pattern and labels: the Lisa, its ProFile and its mouse
- [A schedule in LisaProject](lisaproject.md): tasks linked in order, and the dates LisaProject works out from them
- [A list in LisaList](lisalist.md): a small database, its columns named, its rows typed in and put in order
- [The Lisa in German, Spanish, French and Swedish](international.md): the boot ROM in German and French, and letters typed with the keyboards of four countries
- [Printing on an ImageWriter](printing.md): a letter printed from LisaWrite, and the page that comes out of the printer

## [Programming](sections/programming.md)

- [Programming in Pascal with the Workshop](workshop.md): Apple's development system: a program written, compiled, linked and run
- [BASIC on the Lisa](basic.md): BASIC-Plus and its Workshop: a program of numbered lines typed in, run and saved
- [EhBASIC in the Office System](ehbasic.md): Lee Davison's Enhanced BASIC as a tool of the desktop, and a program that draws

## [Other systems](sections/other-systems.md)

- [Xenix, Unix on the Lisa](xenix.md): Microsoft's Unix installed from eight diskettes, and a shell as root
- [CP/M-68K on the Lisa](cpm.md): Digital Research's CP/M for the 68000: a file written in ED, copied with PIP and erased
- [Writing in WordStar on CP/M](cpm-wordstar.md): the word processor of CP/M, a letter typed and saved
- [Programming in C on CP/M-68K](cpm-c.md): Alcyon C, a program written in MicroEMACS, compiled and run
- [Zork I on CP/M](cpm-zork.md): Infocom's game: the white house, the kitchen, and the game saved and restored
- [The Macintosh XL](macintosh-xl.md): the Lisa as a Mac: MacWorks XL installed on the hard disk, and the Finder
- [MacPaint on the Macintosh XL](macpaint.md): a diskette of the Macintosh, unchanged: a drawing made and saved

## [The machine](sections/the-machine.md)

- [More than one ProFile](two-profiles.md): a 2-port card with a second ProFile, and a document moved to it
- [What is on a Lisa disk](lisainfo.md): `lisainfo` lists the icons and the files of a disk, as a letter is written, filed and thrown away
- [Diagnosing the Lisa with LisaTest](lisatest.md): Apple's diagnostics, the short test of every board and the service level

## How the pictures are made

The pictures of these pages are made by izlisa itself, by a test that goes
through each page as written, with the same disks:

```bash
IZLISA_ACTIVITY_SCREENSHOTS=1 go test ./activities
```

It downloads the disks into `build/cache` and writes the pictures to
`build/activities/images`, to be copied to `doc/activities/images`.
