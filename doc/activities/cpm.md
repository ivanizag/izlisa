# CP/M-68K on the Lisa

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

Before the IBM PC and MS-DOS, the business microcomputers of the late
seventies ran **CP/M**, Gary Kildall's operating system, from his company
Digital Research. It ran on machines of many makers with an 8080 or a Z80,
and WordStar, dBASE II and Microsoft's BASIC were written for it. CP/M is a
prompt, `A>`, where commands are typed, and a few of them built in: `DIR` to
list the files, `TYPE` to show one, `ERA` to erase one, `REN` to rename one.
The rest are programs on the disk, `PIP` to copy, `STAT` for the space
left, `ED` to edit.

Digital Research made a version for Motorola's 68000, **CP/M-68K**, for the
machines that followed. The Lisa has the same processor, and
[cpm68kmac](https://github.com/ivanizag/cpm68kmac) is a port of CP/M-68K 1.3
to the Lisa 2 and the Macintosh Plus. It starts from its own diskette or
ProFile instead of the Office System, and draws its 80 columns on the screen
itself, in the Lisa's own screen font.

This page starts it from its diskette, looks at what is on it, and writes,
copies and erases a file.

## What you need

**`cpm68klisa_floppy.dc42`**, the boot diskette of CP/M-68K for the Lisa,
from the v1.2 release of cpm68kmac: open
[its release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) and
download `cpm68klisa_floppy.dc42` from its assets. It is a 400K diskette,
for the Sony drive of the Lisa 2.

```bash
izlisa cpm68klisa_floppy.dc42
```

What is written on the diskette stays in the file: keep a copy of the one
from the release.

The keyboard of the Lisa has no Control key and no Esc key: in this CP/M
**the Apple key is Control**, and Option too, and **Clear**, on the keypad,
or Apple-[ is ESC.

### On a real Lisa

cpm68kmac has been tried on izlisa only, not yet on a real Lisa. The
diskette is a Disk Copy 4.2 image, which a Floppy Emu takes as it is.

## Start it

1. **Start izlisa with the diskette.** The boot ROM tests the machine, and
   with no ProFile it starts up from the diskette: it reads the start of the
   diskette and finds a program there that loads CP/M. Within forty seconds
   of switching on, CP/M is waiting at its prompt, `A>`: the diskette is
   drive A.

   ![CP/M starting](images/cpm/starting.gif)

   The lines at the top are this version's own: which it is, the memory of
   the Lisa and how much of it is left for programs, the TPA, and the keys
   that stand in for those the Lisa lacks.

## Look around

2. **Type `DIR` and press Return.** The files of the diskette, five on a
   line. A CP/M name is up to eight letters and a type of three: `68K` for
   a program of the 68000. They are Digital Research's own utilities.

   ![DIR](images/cpm/dir.png)

3. **Type `STAT`.** STAT, for status, says how much of the diskette is
   left: 118K of its 400K. `RW` means it can be written to.

   ![STAT](images/cpm/stat.png)

## A file of your own

4. **Type `ED HELLO.TXT`.** ED is Digital Research's line editor, the one
   that came with every CP/M, and since there is no such file it says *NEW
   FILE*. Its prompt is an asterisk. **Type `i`**, for insert, and Return,
   and then the text, with a Return after each line:

   ```
   Hello from CP/M-68K
   on a Lisa 2.
   ```

   ED numbers the lines as they are typed.

   ![ED](images/cpm/ed.png)

5. **Press Apple-Z to stop inserting, then type `e` and Return.** Apple-Z
   is Control-Z, and E, for end, saves the file and goes back to the
   prompt. Control-Z also clears the screen of this version, so the screen
   starts again from the top.

6. **Type `TYPE HELLO.TXT`**, to see it, **then `PIP COPY.TXT=HELLO.TXT`.**
   PIP, the Peripheral Interchange Program, copies files, and its order is
   the other way round from what one might expect: where to, an equals
   sign, and where from. **Then `DIR *.TXT`**: the asterisk stands for any
   name, so it lists the text files, and the copy is there.

   ![PIP](images/cpm/pip.png)

7. **Type `ERA COPY.TXT`**, to erase the copy, **and `DIR *.TXT` again.**
   CP/M asks nothing and keeps nothing: the file is gone.

   ![ERA](images/cpm/era.png)

What is written on the diskette stays on `cpm68klisa_floppy.dc42`, for the
next time, and izlisa can be closed at the prompt.

## What next

[Writing in WordStar on CP/M](cpm-wordstar.md), [Programming in C on
CP/M-68K](cpm-c.md) and [Zork I on CP/M](cpm-zork.md) start CP/M from its
software disk, a ProFile with the programs of CP/M's day.
