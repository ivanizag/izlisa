# BASIC on the Lisa

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

BASIC-Plus was the BASIC of the Lisa. Its copyright, like that of the Pascal
compiler of the Workshop, is SVS's and Apple's. It came with a Workshop
of its own, version 2.0, on four diskettes: installing it makes a ProFile with
the Workshop's command line, where B starts BASIC. It is the classic BASIC of
line numbers, typed in and run, with a full screen to print to.

## What you need

- **BASIC-Plus 2.0**, its four diskettes `basic_plus_1.dc42` to
  `basic_plus_4.dc42`, from
  [`basic-plus_2.0`](https://bitsavers.org/bits/Apple/Lisa/basic-plus_2.0/) on
  Bitsavers.
- **A blank ProFile**: the Workshop of BASIC goes on a disk of its own. A
  ProFile file that does not exist is made blank.

```bash
izlisa -profile basic.dc42 basic_plus_1.dc42
```

The installer writes on the first diskette: keep a copy of the one from
Bitsavers.

## Installing

1. **The ProFile is blank: press Apple-3**, Startup From, **and Apple-2** to
   start up from the diskette. It is the installer of the Workshop 2.0.

   ![The installer](images/basic/installer.png)

2. **Click Install.** The ProFile is not initialized: **click Continue** to
   erase it.

   ![Erase](images/basic/erase.png)

3. **The diskette comes out: put in the diskettes 2, 3 and 4**, each when it
   asks for it, by dropping its file on the window.

   ![Diskette 2](images/basic/insert-2.png)

4. **The system is installed. Click OK**, and put **the diskette 1** back in
   when it asks for it.

   ![Installed](images/basic/installed.png)

5. **Click Finished, and then Start Up**, to start up from the ProFile. The
   command line of the Workshop 2.0 is there: Basic is one of its commands,
   next to Pascal and Cobol.

   ![The Workshop](images/basic/workshop.png)

## A program

1. **Press B.** BASIC says hello, and that it is Ready.

   ![Ready](images/basic/ready.png)

2. **Type the program**, a line at a time, each with its number:

   ```basic
   10 PRINT "N","SQUARE","ROOT"
   20 FOR N = 1 TO 10
   30 PRINT N,N*N,SQR(N)
   40 NEXT N
   50 END
   ```

   BASIC-Plus wants the END: without it, the program runs and then complains
   that there is none.

   ![The program](images/basic/program.png)

3. **Type `RUN`.** The commas of PRINT put each value in a column of its own.

   ![Run](images/basic/run.png)

4. **Type `SAVE "SQUARES"`** to keep it on the ProFile, and **`BYE`** to go
   back to the Workshop.

   ![Bye](images/basic/bye.png)
