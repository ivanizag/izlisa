# The Macintosh XL

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

In January 1985 Apple renamed the Lisa 2/10 the Macintosh XL. It was the same
machine, with a new boot ROM, 3A, and a screen kit that made its pixels
square, 608 by 431 of them, so that Macintosh software would look right on
it. MacWorks XL is what made it a Mac: a program that started from a diskette
and became the Macintosh's ROM, so that the Finder and Mac applications ran
on the Lisa's hardware. This page starts MacWorks XL, installs it on the hard
disk inside the XL, starts up from there, and opens the desk accessories.

## What you need

- **MacWorks XL 3.0**, from
  [`macworks_xl`](https://bitsavers.org/bits/Apple/Lisa/macworks_xl/) on
  Bitsavers: `MacWorksXL_3.0_May1985.dc42`, the MacWorks diskette, and
  `MacWorksXL_Sys_Disk.dc42`, the MacWorks System Disk, a Macintosh disk with
  the System, the Finder and Hard Disk Install.
- **The boot ROM 3A**, which izlisa downloads by itself for the XL.
- **A blank hard disk**, the one izlisa makes when the file is missing.

```bash
izlisa -model xl -widget xl.dc42 MacWorksXL_3.0_May1985.dc42
```

The 3A ROM runs only MacWorks: the Office System, the Workshop and Xenix do
not start on a Macintosh XL. On the Mac, **the Apple key is the Command key**.

## Starting MacWorks

1. **The self-test of the ROM 3A**, its revision at the top right. The
   screen is the XL's, wider than tall in the same proportion as a Mac's.

   ![The self-test](images/macintosh-xl/self-test.png)

2. **The hard disk is blank**, and the ROM says so with the error 84.
   **Press Apple-3**, Startup From:

   ![The hard disk blank](images/macintosh-xl/blank-hard-disk.png)

3. **and Apple-2**, the diskette.

   ![Startup From](images/macintosh-xl/startup-from.png)

4. **MacWorks XL starts**, and asks, as a Mac does, for a disk with a System
   on it: the diskette with a question mark. **Insert the MacWorks System
   Disk** when the MacWorks diskette comes out.

   ![MacWorks XL](images/macintosh-xl/macworks.png)

5. **The Finder of the Macintosh**, with the menus of the Mac and the System
   Disk open.

   ![The Finder](images/macintosh-xl/finder.png)

6. **Double-click the System Folder**: the System, the Finder, the driver of
   the ImageWriter, and the files of the Clipboard, the Note Pad and the
   Scrapbook. Close it with its close box.

   ![The System Folder](images/macintosh-xl/system-folder.png)

## MacWorks on the hard disk

1. **Double-click Hard Disk Install.** It finds the hard disk, which is not a
   Macintosh disk yet: **click Erase**.

   ![Erase](images/macintosh-xl/erase.png)

2. **It initializes the hard disk**, in less time than the three minutes and
   forty seconds it says.

   ![Initializing](images/macintosh-xl/initializing.png)

3. **It copies MacWorks to the hard disk**, so that the XL can start up from
   it without the diskette. **Click OK.**

   ![Copying MacWorks](images/macintosh-xl/copy-macworks.png)

4. **Insert the MacWorks diskette**, as the System Disk comes out,

   ![Insert MacWorks](images/macintosh-xl/insert-macworks.png)

5. **and the System Disk again** when MacWorks is copied: there is one drive,
   and the diskettes take turns in it.

   ![Insert the System Disk](images/macintosh-xl/insert-system.png)

6. **Name the hard disk**: type `Macintosh XL` and **click OK**.

   ![Naming the hard disk](images/macintosh-xl/name.png)

7. **The installation is done.** As it says, the hard disk has MacWorks but
   no System yet. **Click OK.**

   ![Installed](images/macintosh-xl/installed.png)

8. **Move the window of the System Disk** out of the way by its title, down
   and to the left, and **drag the System Folder onto the icon of the hard
   disk**, Macintosh XL, at the right. The Finder copies its six files.

   ![Copying the System Folder](images/macintosh-xl/copying.png)

9. **Double-click the hard disk**: 10 MB, with the System Folder on it.

   ![The hard disk](images/macintosh-xl/hard-disk.png)

## Starting up from the hard disk

1. **Choose Shut Down from the Special menu.** The diskette comes out, and
   MacWorks switches the XL off, as the Lisa's soft power switch lets it.

2. **Switch it on again**: with the drive empty, the ROM starts up from the
   hard disk, and MacWorks takes the System from it. The Finder comes up with
   no diskette at all.

   ![Started from the hard disk](images/macintosh-xl/from-hard-disk.png)

3. **Choose About the Finder**, the first item of the Apple menu. It shows
   the Finder's version, 4.1, and the memory left free for applications:
   908K, out of the XL's megabyte. A click closes it.

   ![About the Finder](images/macintosh-xl/about.png)

## The desk accessories

The Apple menu has the desk accessories of the Mac: small programs in windows
of their own, that open over any application.

1. **Choose Note Pad** and type. It has eight pages; the corner turns them.

   ![The Note Pad](images/macintosh-xl/note-pad.png)

2. **Choose Calculator** and type `12*34=` on the keyboard: 408.

   ![The Calculator](images/macintosh-xl/calculator.png)

3. **Choose Puzzle**, the fifteen tiles to put in order by clicking them.

   ![The Puzzle](images/macintosh-xl/puzzle.png)

4. **Choose Key Caps** and type: the keys light up as they are pressed, and
   what they type appears above them.

   ![Key Caps](images/macintosh-xl/key-caps.png)
