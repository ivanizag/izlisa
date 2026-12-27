# MacPaint on the Macintosh XL

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

MacWorks XL made the Lisa run the software of the Macintosh as it was sold,
on the diskettes of the Mac, with nothing changed in it. This page takes
MacPaint 1.5, a 400K startup diskette of the Mac with System 2.0 and Finder
4.1 on it, starts the Macintosh XL from it, draws a picture and saves it
back on the diskette.

## What you need

- **MacWorks XL 3.0**, `MacWorksXL_3.0_May1985.dc42` from
  [`macworks_xl`](https://bitsavers.org/bits/Apple/Lisa/macworks_xl/) on
  Bitsavers, as in [The Macintosh XL](macintosh-xl.md).
- **MacPaint 1.5**, [`Paint_2.dsk`](https://archive.org/download/mac_Paint_2/Paint_2.dsk)
  at the Internet Archive: a `.dsk`, the bare 409,600 bytes of a 400K
  diskette of the Mac. izlisa takes it as it is, and writes back to it what
  MacPaint saves: work on a copy.
- **The boot ROM 3A**, which izlisa downloads by itself for the XL.

```bash
izlisa MacWorksXL_3.0_May1985.dc42 Paint_2.dsk
```

That is all it takes: izlisa sees that the files are for a Mac, and makes
the machine a Macintosh XL, with no hard disk. The MacWorks diskette goes in
the drive, and `Paint_2.dsk` waits to go in when MacWorks ejects it.

## Starting from the MacPaint diskette

1. **The self-test** of the boot ROM 3A, on the screen of the XL.

   ![The self-test](images/macpaint/self-test.png)

2. **MacWorks loads** from its diskette: with no hard disk, the ROM starts
   up from the diskette by itself. MacWorks then ejects it and asks for a
   disk with a System on it, and the MacPaint diskette goes in.

   ![MacWorks loading](images/macpaint/starting.png)

3. **The Finder** comes from the MacPaint diskette, System 2.0 and Finder
   4.1, and shows it, Paint.

   ![The Finder of the MacPaint diskette](images/macpaint/finder.png)

4. **Open Paint**: MacPaint and the System Folder.

   ![The Paint diskette](images/macpaint/paint-disk.png)

5. **Open MacPaint.** The tools on the left, the line widths below them, the
   patterns along the bottom, and an empty page in the window.

   ![MacPaint](images/macpaint/macpaint.png)

## A drawing

1. **Click the bricks** among the patterns, then the **filled rectangle**, the
   right one of the sixth row of tools, and drag a rectangle on the page. It
   comes out filled with bricks.

   ![A wall of bricks](images/macpaint/bricks.png)

2. **Choose another pattern and the filled oval**, two rows down, and drag an
   oval beside it. Then **the A**, the text tool; choose **24** in the
   FontSize menu, click under the drawing and type `Macintosh XL`.

   ![The drawing](images/macpaint/drawing.png)

3. **Choose Show Page from the Goodies menu**: the whole page, 8 by 10
   inches, with the drawing in its corner, and the rectangle where the window
   shows it. Click OK to go back.

   ![Show Page](images/macpaint/show-page.png)

4. **Choose About MacPaint from the Apple menu**: version 1.5, by Bill
   Atkinson. Click OK.

   ![About MacPaint](images/macpaint/about.png)

## Saving it

1. **Choose Save As from the File menu** and type a name, `XL Drawing`.

   ![Save As](images/macpaint/save.png)

2. **Click Save**, then **choose Quit from the File menu**. Back in the
   Finder, the drawing is on the Paint diskette next to MacPaint, and so it
   is in the `.dsk` file when izlisa exits: any Mac emulator can open it.

   ![The drawing on the diskette](images/macpaint/saved.png)
