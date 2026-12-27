# What is on a Lisa disk

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

The Lisa shows a disk as icons: documents, folders, stationery pads. Under
them the Lisa OS has files, with names nobody was meant to see. `lisainfo`
shows both without starting the Lisa: it reads the image of a diskette or of a
hard disk and lists what is on it, and never writes on it.

This page looks at a diskette as Apple made it, and then at a ProFile as a
letter is written on it, put in a folder and thrown away.

## What you need

- **`lisainfo`**. It is in the archive of
  [the releases](https://github.com/ivanizag/izlisa/releases) after 0.4.0,
  beside izlisa. With the sources, it is `go run ./frontend/lisainfo` in place
  of `lisainfo`.
- **The LisaCalc diskette**, `682-0088-A_LisaCalc_3.0.dc42`, from
  [`Lisa_Office_System_3.1.7z`](https://bitsavers.org/bits/Apple/Lisa/office_3.x/Lisa_Office_System_3.1.7z).
- A ProFile with the Office System and LisaWrite, as the first part of
  [A letter in LisaWrite](lisawrite.md) leaves it.

`lisainfo` runs in a terminal. Use it with the Lisa switched off: while it is
on, the last changes may not be in the file yet.

## A diskette

1. **Ask about the LisaCalc diskette:**

   ```
   $ lisainfo 682-0088-A_LisaCalc_3.0.dc42
   In the volume header of the diskette "AOS 3.0", block 28.
   On the Desktop it is "LisaCalc – 3.0".
   Formatted on the Lisa 00100168 ($000100A8).
   ...
   ```

   The disk has two names. "AOS 3.0" is the one of the volume, the same on
   every disk the Office System initializes; the other is the one under its
   icon. The number is the serial number of the Lisa that formatted it, one of
   Apple's.

   The rest, left out here, is the copy of the parameter memory the disk
   carries, and the files protected against copying. [The
   options](../options.md#what-a-disk-or-a-parameter-memory-has) explain them.

2. **Ask for the list too, with `-list`:**

   ```
   $ lisainfo -list 682-0088-A_LisaCalc_3.0.dc42
   ...
     On the Desktop, what the Lisa shows when you open this disk:
       Name                                 Blocks  Created           Kind
       Clipboard                                                      clipboard
       LisaCalc – 3.0                                                 diskette
         LisaCalc                               99  1984-04-08 03:14  tool 3
         LisaCalc Examples                       9  1984-06-15 14:55  folder
           Getting Started                       9  1984-06-15 14:56  LisaCalc stationery pad
         LisaCalc Paper                             1984-06-15 14:55  LisaCalc stationery pad
       Wastebasket                                                    wastebasket
   ```

   These are the icons, each inside what holds it, with the size in blocks of
   512 bytes and the date each was created. It is what the window of the
   diskette shows, and also what is in its folder, without opening it:

   ![The LisaCalc diskette](images/lisacalc/diskette-window.png)

3. **After them come the system files:**

   ```
     System files, how the Lisa stores it: 13. 642 blocks free of 800.
       Name                                  Bytes  Modified          Belongs to
       {!CATALOG}                             2560  1984-06-15 15:30
       {!CATALOG}$R                            512  1984-05-31 17:08
       {!SaveDesktop}                           14  1984-06-15 15:30
       {D109T3}                               4096  1984-06-15 14:56  Getting Started
       {F108}                                    0                    LisaCalc Examples
       {T3}CircleBox                           512  1984-06-15 14:54  LisaCalc
       ...
       {T3}obj                                3584  1984-06-15 14:54  LisaCalc
       {T3}PHRASE                            27443  1984-06-15 14:54  LisaCalc
       ...
   ```

   The names say what each file belongs to, and the last column translates them:
   `{T3}` is the tool 3, LisaCalc; `{D109T3}` is the document 109, made with
   the tool 3; `{F108}` is the folder 108. The icons themselves are in
   `{!CATALOG}`.

## A ProFile of your own

Now a disk that changes. **Start the Lisa:**

```bash
izlisa -profile profile.dc42
```

1. **Click the Disk icon and type `Work`**, then Return. That is how
   anything is renamed on the Lisa.

   ![The Disk, renamed](images/lisainfo/renamed.png)

2. **Open the disk, click Empty Folders and choose Tear Off Stationery from
   File/Print.** Type `Letters` and Return to name the folder.

3. **Double-click LisaWrite Paper**, and type `To Apple` and Return to name
   the sheet.

   ![The folder and the letter](images/lisainfo/named.png)

4. **Double-click the sheet, write a line or two**, and choose Save & Put
   Away from File/Print.

   ![The letter](images/lisainfo/letter.png)

5. **Drag the letter to the folder**, and open the folder to see it there.

   ![The letter in the folder](images/lisainfo/folder.png)

6. **Press F1**, the power switch, and wait for the Lisa to switch off. Then
   ask:

   ```
   $ lisainfo -list profile.dc42
   In the volume header of the hard disk "AOS 3.0", block 46.
   On the Desktop it is "Work".
   ...
     On the Desktop, what the Lisa shows when you open this disk:
       Name                                 Blocks  Created           Kind
       Clipboard                                                      clipboard
       Preferences                                                    preferences
       Wastebasket                                                    wastebasket
       Work                                                           hard disk
         Calculator                             58  1985-04-01 10:07  calculator
         Clock                                  34  1985-04-01 10:07  clock
         Empty Folders                              1985-04-01 10:10  folder pad
         Letters                                 3  1985-04-01 10:07  folder
           To Apple                              3  1985-04-01 10:07  LisaWrite document
         LisaWrite                             270  1984-04-08 01:35  tool 1
         LisaWrite Paper                            1984-06-15 15:00  LisaWrite stationery pad

     System files, how the Lisa stores it: 83. 15904 blocks free of 19448.
       Name                                  Bytes  Modified          Belongs to
       ...
       {D13T1}                                1024  1985-04-01 10:10  To Apple
       {F12}                                     0                    Letters
       ...
   ```

   The disk has its new name, and the letter is in its folder. In the files,
   the letter is `{D13T1}`: the document 13, of the tool 1, LisaWrite. Your
   dates and numbers will be others. The files that belong to nothing are the
   Lisa OS, its libraries, the fonts and the drivers.

## The wastebasket

1. **Start the Lisa again.** It comes back with the folder open. **Choose Set
   Aside Everything from File/Print.**

   ![Set aside](images/lisainfo/set-aside.png)

2. **Drag Letters to the Wastebasket**, and double-click the Wastebasket to
   see it there.

   ![The Wastebasket](images/lisainfo/wastebasket.png)

3. **Switch the Lisa off and ask again:**

   ```
   $ lisainfo -list profile.dc42
   ...
       Wastebasket                               3                    wastebasket
         Letters                                 3  1985-04-01 10:07  folder
           To Apple                              3  1985-04-01 10:07  LisaWrite document
       Work                                                           hard disk
         Calculator                             58  1985-04-01 10:07  calculator
   ...
     System files, how the Lisa stores it: 83. 15904 blocks free of 19448.
   ```

   The folder has only changed places. Its files are all there, and the disk
   has as many blocks free as before: what is thrown away on the Lisa takes
   its space until the Wastebasket is emptied.

## Other disks

`lisainfo` takes several files at once, which helps to tell apart a folder of
images: `lisainfo *.dc42` gives the name of each. The disks of [the
Workshop](workshop.md) and [BASIC-Plus](basic.md) have system files but nothing
on the Desktop, which has not used them. The disks of other systems, Xenix,
CP/M-68K or the Macintosh, have no Lisa file system, and `lisainfo` says so.
