# izlisa

An Apple Lisa 2 emulator written in Go, built on
[iz68000](https://github.com/ivanizag/iz68000), with components copied from
[izmac](https://github.com/ivanizag/izmac).

Work in progress: see [the plan](doc/plan.md). [Things to do with a
Lisa](doc/activities/README.md) walks through installing the Office System, its
tools and LisaTest, step by step.

## Installing

No installation required. [Download](https://github.com/ivanizag/izlisa/releases)
the archive for Linux, Windows or macOS and run the single executable inside.

On macOS it can also be installed with homebrew:

```bash
brew install ivanizag/tap/izlisa
```

Or run it from the source:

```
go run ./frontend/lisaebiten -profile los.dc42 [diskette.dc42]
```

The window draws each pixel of the Lisa as 2 by 3, which is how it looked. F1 is the
power switch, Ctrl-F2 resets, F5 runs at full speed, F9 shows a keyboard under the
screen to click its keys, F12 saves the screen and Pause stops it; click the window to use the mouse and right click to give it back. Alt or
Super is the Apple key and Control is Option. Drop a diskette image on the window to
insert it. Closing the window presses the power switch so the Office System can save
and switch off; closing it again stops it at once.

The headless frontend runs without a window, for tests and scripts:

```
go run ./frontend/headless -frames 120 -png screen.png -wav sound.wav
```

The boot ROM revision H is downloaded from bitsavers the first time.

Diskette images go on the command line, the ProFile with `-profile` (a blank one is
made if the file is missing, of 10 MB, or of 5 MB with `-profilesize 5`). The parameter memory is kept in `izlisa_pram.bin`, or the file `-pram` names.
`-serial-a` and `-serial-b` say what is on the serial ports: `file:PATH` keeps what the
Lisa sends, `tcp:HOST:PORT` connects to a server and `listen:ADDRESS` waits for one, both
ways. The Office System uses a port once Preferences, Connect Devices, has a Serial Cable
on it; LisaTerminal then talks through it.
`-slot1`, `-slot2` and `-slot3` put Apple's 2-port parallel card in a slot, with a
ProFile on each of its connectors if wanted: `-slot2 parallel,lower=profile:a.dc42,upper=profile:b.dc42`.
Its ROM is downloaded from bitsavers the first time. The card works in slots 1 and 2;
in slot 3 its self test fails with error 93, see `doc/plan.md`.

An ImageWriter, whose pages come out as PNG files, goes on a serial port with
`-serial-b imagewriter:PREFIX`, on a connector of the card with
`upper=imagewriter:PREFIX`, or on the built-in parallel port, in place of the ProFile,
with `-parallel-printer PREFIX`. The Office System prints to it once Preferences,
Connect Devices, has an Imagewriter on that port; the pages are `PREFIX_001.png` and
on, `izlisa_page_001.png` without a prefix.
The Office System diskettes on Bitsavers carry the settings of the Lisa they were
made on, which started up from a card in slot 2: after installing, choose the
ProFile on the parallel connector in Preferences, Select Defaults, Start Up From. `-script` runs steps after the frames: a number of
frames, `cmd-N` for Command and a digit, `click=X,Y`, `dclick=X,Y`, `drag=X,Y,X2,Y2`,
`key=Apple+S`, `type=TEXT` (`_` a space, `|` a Return), `menu=X` and `close`, `png=FILE`,
`power`, and `disk=FILE` to insert a diskette once the drive is empty; the steps are
those of the `operator` package. Installing the Lisa Office System 3.1 from its
diskettes:

```
D=Lisa_Office_System_3.1
go run ./frontend/headless -profile los.dc42 -frames 1500 -png done.png -script "
  cmd-3 300 cmd-2 3000 click=600,216 1500 click=607,121 3000 click=600,173 1500
  click=590,70 disk=$D/2.dc42 disk=$D/3.dc42 disk=$D/4.dc42 disk=$D/5.dc42
  disk=$D/1.dc42 3000 click=607,118 2000 click=600,70 3000 click=600,70 3000
  " $D/1.dc42
go run ./frontend/headless -profile los.dc42 -frames 6000 -png desktop.png
```

The clicks are Install, OK (use the parallel port disk), Continue (erase it), Don't
Share, then OK, Finished and Off. Diskettes are written back to their files, so work on
copies.
