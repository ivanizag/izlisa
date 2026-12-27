# EhBASIC in the Office System

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

The BASIC of the Lisa, [BASIC-Plus](basic.md), lived outside the Office
System, at the command line of a Workshop of its own. Apple's way of bringing
a program like that onto the desktop was **QuickPort**, a library of the Lisa
Workshop 3.0: a program that reads and writes text, as it would on a
terminal, is linked with it and becomes a tool of the Office System, with an
icon, a stationery pad and a window of its own.

[EhBasicLisa](https://github.com/ivanizag/EhBasicLisa) is Lee Davison's
Enhanced 68k BASIC 3.52 made into such a tool, built with the Workshop 3.0
and QuickPort as a developer of 1984 would have built it. It has the graphics
statements of Davison's EhBASIC for EASy68K, drawn with QuickDraw in a panel
above the text.

This page starts the Office System with EhBASIC installed, runs a program of
numbers and one that draws, saves the drawing's program and loads it again,
and then installs the tool from its diskette on a Lisa that does not have it.

## What you need

From the [v1.0 release](https://github.com/ivanizag/EhBasicLisa/releases/tag/v1.0)
of EhBasicLisa, in its assets:

- **`EhBASIC.image`**, a 10 MB ProFile with the Office System 3.1 and EhBASIC
  installed, ready to start.
- **`EhBASIC.dc42`**, the tool diskette, to install EhBASIC on a Lisa that
  already has the Office System. Only the last part of this page needs it.

```bash
izlisa EhBASIC.image
```

What is written on the ProFile stays in the file: keep a copy of the one from
the release.

EhBASIC is Copyright Lee Davison, and may be freely distributed for personal
use only. `EhBASIC.image` has the Office System 3.1 in it as well, which is
Apple's.

## Open EhBASIC

1. **Start izlisa with the ProFile, and open the Disk.** Next to the Clock
   and the Calculator are EhBASIC, the tool, and EhBASIC Paper, its
   stationery pad.

   ![The Disk](images/ehbasic/disk.png)

2. **Open EhBASIC.** Its window is a terminal of QuickPort, with menus of its
   own, Terminal Specifics and Execution among them. BASIC has 128K for
   programs and variables, and says it is Ready.

   ![Ready](images/ehbasic/ready.png)

## A program of numbers

3. **Type the program**, a line at a time, each with its number:

   ```basic
   10 PRINT "N","SQUARE","ROOT"
   20 FOR N=1 TO 10
   30 PRINT N,N*N,SQR(N)
   40 NEXT
   ```

   **Then type `RUN`.** The commas of PRINT put each value in a column of its
   own. Enter works as Return, and Apple-period stops a program that runs
   for too long, as Control-C does in EhBASIC elsewhere.

   ![Squares](images/ehbasic/squares.png)

## A program that draws

4. **Type `NEW`**, to forget the program, **and then this one:**

   ```basic
   10 FOR I=0 TO 130 STEP 5
   20 LINE 10,I,10+I*1.6,130
   30 NEXT
   40 FOR R=10 TO 60 STEP 10
   50 ELLIPSE 310-R,65-R,310+R,65+R
   60 NEXT
   70 MOVE 400,65
   80 FOR X=400 TO 590 STEP 2
   90 LINE X,65-55*SIN((X-400)/15)
   100 NEXT
   ```

   `LINE` with four numbers draws from one point to another, and with two
   from where the pen is: `MOVE` puts the pen down without drawing. `ELLIPSE`
   draws the ellipse in a rectangle. 0,0 is the top left.

5. **Type `RUN`.** The first statement that draws opens the graphics panel,
   150 pixels high, above the text: a program that does not draw never sees
   it. Lines that make a curve, circles, and a sine wave. The pixels of the
   Lisa are taller than they are wide, so the circles come out as ovals.

   ![The drawing](images/ehbasic/drawing.png)

   The other statements are `POINT`, `RECT`, the filled `RECTF` and
   `ELLIPSEF`, `SIZE` for the width of the pen and `MODE` for how it draws:
   the [README of EhBasicLisa](https://github.com/ivanizag/EhBasicLisa#graphics)
   lists them.

## Save it and load it

6. **Type `SAVE "PICTURE"`**, then **`NEW`** and **`LIST`**: the program is
   gone. **Type `LOAD "PICTURE"`** and **`LIST 10-30`**: it is back.

   ![Loaded](images/ehbasic/loaded.png)

   SAVE writes the program as text, in a Workshop text file,
   `PICTURE.TEXT`, at the top of the ProFile. The Office System does not
   show such files on the desktop: only LOAD sees them.

## Install it from its diskette

The ProFile of the release has EhBASIC already. On a Lisa with the Office
System of your own, as [Installing the Office System](installing.md) leaves
it, the tool comes on a diskette.

7. **Put in `EhBASIC.dc42`**, by dropping its file on the window, **and open
   the Diskette.** It has the tool and its paper.

   ![The diskette](images/ehbasic/diskette.png)

8. **Drag EhBASIC, and then EhBASIC Paper, onto the Disk icon**, at the
   bottom right. They are copied to the ProFile, and are there when the Disk
   is opened.

   ![Installed](images/ehbasic/installed.png)

The diskette does not start the Lisa by itself: started from it, the Lisa
ejects it and offers to start up from another disk.

## What next

The [EhBASIC language reference](https://philpem.me.uk/leeedavison/68k/ehbasic/language.html)
has the rest of the language, and the
[README of EhBasicLisa](https://github.com/ivanizag/EhBasicLisa) how it is
built, by the Workshop running in izlisa.
