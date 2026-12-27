# Printing on an ImageWriter

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

The Lisa printed everything as pictures: the page is drawn as it is on the
screen, fonts and all, and sent to the printer dot by dot. Its printer was the
ImageWriter, on a serial port, or its twin the Apple Dot Matrix Printer, on a
parallel one. izlisa has an ImageWriter that prints to PNG files, one per page.
This page connects it, writes a letter and prints it.

## What you need

- A ProFile with the Office System and LisaWrite, as [A letter in
  LisaWrite](lisawrite.md) leaves it.

Start izlisa with an ImageWriter on the serial port B, the one a printer goes
on, its pages named after `page`:

```bash
izlisa -profile profile.dc42 -serial-b imagewriter:page
```

## Connecting the printer

The Lisa does not look for a printer: Preferences says what is on each port.

1. **Open Preferences** and **click Connect Devices**, then **Serial B
   Connector**. It says Nothing.

   If a note says that Preferences has been told of a card in slot 2 or 3,
   click OK: the Lisa the Bitsavers diskettes were made on had cards there.

   ![Serial B](images/printing/serial-b.png)

2. **Click Imagewriter / || DMP.** The port has a printer from now on, for
   every tool.

   ![Connected](images/printing/connected.png)

3. **Choose Set Aside Everything from File/Print.**

## A letter

1. **Open the Disk, double-click LisaWrite Paper**, and **double-click the
   sheet torn off it.**

2. **Type a letter.** Select its first line, and **choose Bold and then 18
   Point from Type Style.**

   ![The letter](images/printing/letter.png)

## Printing

1. **Open File/Print.** Its last four items are printing: Print As Is prints
   with the settings the document has; Format for Printer changes them; Print
   asks which pages and how many copies; and Monitor the Printer shows what is
   being printed.

   ![File/Print](images/printing/file-print.png)

2. **Choose Format for Printer.** The document is formatted for the
   ImageWriter on serial port B: letter paper, upright, at high resolution.
   With more than one printer connected, New Printer picks another. **Click
   OK.**

   ![Format for Printer](images/printing/format.png)

3. **Choose Print As Is**, and then **Monitor the Printer**, while it prints.
   The Lisa prints in the background: the letter can be worked on, or put
   away, and the printer goes on.

   ![Monitor the Printer](images/printing/monitor.png)

4. **Click OK.** When the page is done, izlisa says so:

   ```
   The printer has finished a page: page_001.png
   ```

   ![Printed](images/printing/printed.png)

## The page

The page as the ImageWriter printed it, at half its size. The ImageWriter
prints 144 dots to the inch both ways, finer than the screen's 72 dots: the
Lisa draws the page again at the printer's resolution, so the letters are
smoother on paper than on the screen.

![The printed page](images/printing/page.png)

## The parallel printer

The Apple Dot Matrix Printer, the ImageWriter with a parallel port, goes on the
parallel port in place of the ProFile, or on a connector of the 2-port
parallel card:

```bash
izlisa -profile profile.dc42 -slot2 parallel,upper=imagewriter:page
```

In Preferences it is connected on the card's connector: Expansion Slot 2, 2
Port Card, Upper Connector, Imagewriter / || DMP; and chosen for a document
with New Printer in Format for Printer, where it is "slot 2 connector 2".
