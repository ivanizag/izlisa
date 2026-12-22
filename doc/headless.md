# The headless frontend

The headless frontend runs the Lisa without a window, for tests and scripts. It
takes the [options](options.md) of the window, and some of its own:

```bash
go run ./frontend/headless -frames 120 -png screen.png -wav sound.wav
```

| Option | |
|---|---|
| `-frames N` | frames to run, 60 a second, before the script |
| `-png FILE` | the screen at the end, as a PNG |
| `-wav FILE` | the sound, as a WAV |
| `-floppyboot` | press Apple-2 at the boot menu once the frames have run, and run `-after N` frames more |
| `-disasm ADDRESS` | disassemble at a hex address at the end, `-disasmcount N` instructions |
| `-cpuprofile FILE` | a CPU profile of the run, for `go tool pprof` |
| `-script STEPS` | steps to run after the frames |

## Scripts

`-script` takes steps separated by spaces. They are those of the
[`operator`](../operator) package:

| Step | |
|---|---|
| a number | run that many frames |
| `idle=N,MAX` | run until the disks (ProFile, card ProFile or diskette) have been used and then not read or written for N frames, and MAX frames at most: to wait for a long job, such as a build, without guessing how long it takes. The quiet counts from the first use, as a job may compute a while before it reaches a disk |
| `click=X,Y`, `dclick=X,Y` | click or double-click a point of the screen |
| `down=X,Y`, `up=X,Y` | press and let go the button |
| `hold`, `release` | press and let go the button where the pointer is |
| `drag=X,Y,X2,Y2` | press on one point and let go on another, as for a menu |
| `menu=X` and `close` | open the menu whose title is at X, and close it |
| `key=Apple+S` | press keys together, named as on the layout |
| `cmd-N` | Apple and a digit |
| `type=TEXT` | type, with `_` for a space and `\|` for Return, on the keyboard of `-keyboard`, with Shift and Option as it takes, and an accented letter no key has as its accent and the letter |
| `disk=FILE` | insert a diskette once the drive is empty |
| `png=FILE` | the screen, at that point |
| `power` | press the power switch |
| `forget` | find the pointer again from the corner, as the system puts it in the middle when it starts |

Installing the Lisa Office System 3.1 from its five diskettes on a blank
ProFile:

```bash
D=Lisa_Office_System_3.1
go run ./frontend/headless -pram "" -profile los.dc42 -frames 1 -png done.png -script "
  cmd-3 300 cmd-2 3000 click=600,216 1500 click=607,121 3000 click=600,173 1500
  click=590,70 10000 click=607,118 2000 click=600,70 3000 click=600,70 3000
  " $D/1.dc42 $D/2.dc42 $D/3.dc42 $D/4.dc42 $D/5.dc42 $D/1.dc42
go run ./frontend/headless -pram "" -profile los.dc42 -frames 6000 -png desktop.png
```

The clicks are Install, OK (use the parallel port disk), Continue (erase it),
Don't Share, then OK, Finished and Off. The diskettes go in by themselves, each
when the installer ejects the one before, and the first again at the end. `-pram ""` starts each time with a
blank parameter memory: the one the installed system leaves says to start up
from a card in slot 2 (see [the options](options.md#disks-and-memory)).

The [activities](activities/README.md) do the same from Go, with the
`operator` package, and are a fuller example.
