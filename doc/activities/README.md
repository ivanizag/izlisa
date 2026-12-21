# Things to do with a Lisa

[Back to the README](../../README.md)

izlisa runs the real boot ROM and the real software of the Lisa 2, so it is a
way of finding out first hand what using one was like in 1984: a desktop of
documents rather than programs, stationery pads to tear sheets off, and seven
tools that worked together on one screen. These pages each take one thing a
Lisa user did and walk through it, step by step, with what you will see on the
way.

Each page says what you need. izlisa downloads the boot ROM by itself; the
disks of Apple's and Microsoft's software come from
[Bitsavers](https://bitsavers.org/bits/Apple/Lisa/), those of CP/M from
cpm68kmac, and EhBASIC from EhBasicLisa:

- **The Lisa Office System 3.1**,
  [`Lisa_Office_System_3.1.7z`](https://bitsavers.org/bits/Apple/Lisa/office_3.x/Lisa_Office_System_3.1.7z),
  the five diskettes of the system and one or two for each tool. It is a 7-Zip
  archive: 7-Zip, `7z x` or The Unarchiver open it.
- **LisaTest**,
  [`077-0140_lisa2_sys_dia_3.0.dc42`](https://bitsavers.org/bits/Apple/Lisa/diagnostics/077-0140_lisa2_sys_dia_3.0.dc42),
  the diagnostics diskette of the Lisa 2.
- **The Lisa Workshop 3.0**, from
  [`workshop_3.0`](https://bitsavers.org/bits/Apple/Lisa/workshop_3.0/),
  the development system, on nine diskettes.
- **BASIC-Plus 2.0**, from
  [`basic-plus_2.0`](https://bitsavers.org/bits/Apple/Lisa/basic-plus_2.0/),
  on four diskettes.
- **Lisa Xenix 3.0**, from
  [`xenix_3.0_rel1.0`](https://bitsavers.org/bits/Apple/Lisa/xenix_3.0_rel1.0/),
  a boot diskette and seven of the system.
- **MacWorks XL 3.0**, from
  [`macworks_xl`](https://bitsavers.org/bits/Apple/Lisa/macworks_xl/),
  the MacWorks diskette and its System Disk, for the Macintosh XL.
- **MacPaint 1.5**, [`Paint_2.dsk`](https://archive.org/download/mac_Paint_2/Paint_2.dsk)
  at the Internet Archive, a startup diskette of the Macintosh.
- **CP/M-68K for the Lisa**, from the
  [v1.2 release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) of
  [cpm68kmac](https://github.com/ivanizag/cpm68kmac):
  `cpm68klisa_floppy.dc42`, its boot diskette, and
  `cpm68klisa_software.image`, a ProFile of CP/M software.
- **EhBASIC for the Office System**, from the
  [v1.0 release](https://github.com/ivanizag/EhBasicLisa/releases/tag/v1.0) of
  [EhBasicLisa](https://github.com/ivanizag/EhBasicLisa): `EhBASIC.image`, a
  ProFile with the Office System and EhBASIC installed, and `EhBASIC.dc42`,
  its tool diskette.

The pictures of these pages are made by izlisa itself, by a test that goes
through each page as written:

```bash
IZLISA_ACTIVITY_SCREENSHOTS=1 go test ./activities
```

It downloads the disks above into `build/cache` and writes the pictures to
`build/activities/images`, to be copied to `doc/activities/images`.

## Getting started

### [Installing the Office System](installing.md)

<a href="installing.md"><img src="images/installing/installer.png" width="320" alt="The installer of the Office System"></a>

A Lisa came with a blank ProFile and five diskettes. Start from the diskette,
erase the ProFile, feed the installer its diskettes, and tell the Lisa to start
up from the ProFile from then on.

### [Learning the Lisa with LisaGuide](lisaguide.md)

<a href="lisaguide.md"><img src="images/lisaguide/apple-buttons.png" width="320" alt="LisaGuide's apple buttons"></a>

The diskette that taught the Lisa: the mouse and the menus exercise by
exercise, a diskette opened, and the overview and summary of every topic.

### [First steps on the desktop](first-steps.md)

<a href="first-steps.md"><img src="images/first-steps/calculator.png" width="320" alt="The Calculator on the desktop"></a>

The Disk, the Clock and the Calculator; stationery pads, and a folder torn off
one; Set Aside; and switching off, after which the Lisa puts everything back
where it was.

## The Office System

### [A letter in LisaWrite](lisawrite.md)

<a href="lisawrite.md"><img src="images/lisawrite/letter.png" width="320" alt="A letter in LisaWrite"></a>

Install a tool from its diskette, then write a letter on a sheet torn off the
LisaWrite pad, with its heading large, bold and centred.

### [A budget in LisaCalc, drawn by LisaGraph](lisacalc.md)

<a href="lisacalc.md"><img src="images/lisacalc/pie.png" width="320" alt="A budget as a pie in LisaGraph"></a>

A budget with its total by a formula, its figures copied and pasted into
LisaGraph, which draws them as bars and then as a pie. And the copy
protection: the first copy of a tool ties it to one Lisa.

### [A diagram in LisaDraw](lisadraw.md)

<a href="lisadraw.md"><img src="images/lisadraw/diagram.png" width="320" alt="A diagram in LisaDraw"></a>

Boxes, an oval and lines from the palette, a pattern to fill with, and labels:
a diagram of the Lisa, its ProFile and its mouse.

### [A schedule in LisaProject](lisaproject.md)

<a href="lisaproject.md"><img src="images/lisaproject/tasks.png" width="320" alt="A schedule in LisaProject"></a>

Tasks drawn as boxes between the start and the end of a project, linked in
order, and the dates that LisaProject works out from them.

### [A list in LisaList](lisalist.md)

<a href="lisalist.md"><img src="images/lisalist/in-order.png" width="320" alt="A list in LisaList"></a>

A small database: its columns named, its rows typed in, and the list shown in
order.

### [Printing on an ImageWriter](printing.md)

<a href="printing.md"><img src="images/printing/page.png" width="240" alt="A page printed on the ImageWriter"></a>

The printer connected in Preferences, a letter printed from LisaWrite, and the
page that comes out of the ImageWriter, which izlisa writes as a picture.

## Programming

### [Programming in Pascal with the Workshop](workshop.md)

<a href="workshop.md"><img src="images/workshop/run.png" width="320" alt="A Pascal program run in the Workshop"></a>

Apple's development system, on a ProFile of its own: a program written in its
editor, compiled, linked with the library of Pascal, and run.

### [BASIC on the Lisa](basic.md)

<a href="basic.md"><img src="images/basic/run.png" width="320" alt="A BASIC program run on the Lisa"></a>

BASIC-Plus and the Workshop it comes with, installed on a ProFile: a program
of numbered lines typed in, run, and saved.

### [EhBASIC in the Office System](ehbasic.md)

<a href="ehbasic.md"><img src="images/ehbasic/drawing.png" width="320" alt="A drawing of EhBASIC in the Office System"></a>

Lee Davison's Enhanced BASIC as a tool of the desktop, built with QuickPort:
a program run in its window, another that draws with QuickDraw, and the
program saved and loaded.

## Other systems

### [Xenix, Unix on the Lisa](xenix.md)

<a href="xenix.md"><img src="images/xenix/files.png" width="320" alt="Xenix on the Lisa"></a>

Microsoft's Unix, installed on a ProFile from eight diskettes: the boot
program, hdinit, the distribution read with tar, and a shell as root.

### [CP/M-68K on the Lisa](cpm.md)

<a href="cpm.md"><img src="images/cpm/pip.png" width="320" alt="CP/M-68K on the Lisa"></a>

Digital Research's CP/M for the 68000, started from its own diskette: its
files, the space left, and a file written in ED, copied with PIP and erased.

### [Writing in WordStar on CP/M](cpm-wordstar.md)

<a href="cpm-wordstar.md"><img src="images/cpm-wordstar/letter.png" width="320" alt="A letter in WordStar"></a>

The word processor of CP/M, from a ProFile of CP/M software: a letter typed,
wrapped as it goes, and saved, every command a Control key.

### [Programming in C on CP/M-68K](cpm-c.md)

<a href="cpm-c.md"><img src="images/cpm-c/fib.png" width="320" alt="A C program compiled and run on CP/M-68K"></a>

Alcyon C, the compiler CP/M-68K was written with: its example compiled, and
a program written in MicroEMACS, compiled and run.

### [Zork I on CP/M](cpm-zork.md)

<a href="cpm-zork.md"><img src="images/cpm-zork/kitchen.png" width="320" alt="Zork I on CP/M"></a>

Infocom's game of words, in its version for CP/M: the white house, the
mailbox and the kitchen, and the game saved and restored.

### [The Macintosh XL](macintosh-xl.md)

<a href="macintosh-xl.md"><img src="images/macintosh-xl/calculator.png" width="320" alt="The Macintosh XL with its desk accessories"></a>

The Lisa as a Mac: the boot ROM 3A and its square pixels, MacWorks XL from
its diskette, installed on the hard disk with Hard Disk Install, the Finder
started up from there, and the desk accessories.

### [MacPaint on the Macintosh XL](macpaint.md)

<a href="macpaint.md"><img src="images/macpaint/drawing.png" width="320" alt="MacPaint on the Macintosh XL"></a>

A diskette of the Macintosh, unchanged, on the XL: MacPaint 1.5 and its
System started by MacWorks, a drawing of patterns and text, and the drawing
saved back on the diskette.

## The machine

### [More than one ProFile](two-profiles.md)

<a href="two-profiles.md"><img src="images/two-profiles/archive.png" width="320" alt="A second ProFile on the desktop"></a>

A 2-port parallel card in slot 2 with a second ProFile on it: initialized,
named, and a document moved to it by dragging.

### [Diagnosing the Lisa with LisaTest](lisatest.md)

<a href="lisatest.md"><img src="images/lisatest/passed.png" width="320" alt="LisaTest passed"></a>

Apple's diagnostics diskette: the short test of every board, and the service
level that checks one board at a time.
