# More than one ProFile

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

A Lisa 2 has one parallel port, for its ProFile. More disks went on Apple's
2-port parallel card, in one of the three expansion slots inside the back
panel, with a ProFile on each of its two connectors: three ProFiles in all,
or seven with a card in every slot. The Office System shows each disk as an
icon on the desktop, and a document moves between them by dragging.

This page adds a second ProFile, empty, on the card in slot 2, makes it ready
for the Office System, and moves a document to it.

## What you need

- A ProFile with the Office System and LisaWrite, as [A letter in
  LisaWrite](lisawrite.md) leaves it.

The card is put in a slot when izlisa starts, with what is on its connectors;
a ProFile file that does not exist yet is made blank, 10 MB:

```bash
izlisa -profile profile.dc42 -slot2 parallel,lower=profile:archive.dc42
```

izlisa downloads the card's ROM from Bitsavers the first time, as it does the
boot ROM.

The card is in slot 2 because the Preferences of the Office System, as it
comes off the Bitsavers diskettes, already says there is a 2-port card there.
On another Lisa, Preferences has to be told, in Connect Devices, Expansion
Slot 2, before the Lisa uses the card.

## Making it ready

1. **The Lisa starts, and asks about the disk on slot 2, connector 1**, the
   lower connector of the card. A blank ProFile is not in the format of the
   Office System. **Click Initialize.**

   ![Not in the Lisa format](images/two-profiles/not-lisa-format.png)

2. **The Lisa initializes it**, which takes a couple of minutes for a 10 MB
   ProFile: it writes every block of it.

   ![Initializing](images/two-profiles/initializing.png)

3. **A second disk is on the desktop**, on the left, also named Disk.

   ![A new disk](images/two-profiles/new-disk.png)

4. **Click its name, type `Archive` and click on the desktop.** Any icon is
   renamed this way, documents and folders too.

   ![Named](images/two-profiles/named.png)

## Moving a document

1. **Open the Disk, double-click LisaWrite Paper and open the sheet torn off
   it.** Type a line, and **choose Save & Put Away from File/Print.**

   ![A note](images/two-profiles/note.png)

2. **Drag the sheet to the Archive icon.** It leaves the Disk: dragging an
   icon to another disk moves it. To copy it instead, choose Duplicate from
   File/Print first and drag the copy, as the tools are installed from their
   diskettes.

   ![Moved](images/two-profiles/moved.png)

3. **Double-click the Archive** to see it there.

   ![The Archive](images/two-profiles/archive.png)

## Switching off and on

**Press the power switch** (F1), and start izlisa again with the same
command. The Lisa finds both ProFiles, and puts the Archive window back where
it was.

![Again](images/two-profiles/again.png)

## Starting up from the card

The startup menu of the boot ROM, which a key pressed during the self test
brings up, lists the
card's connectors too: Apple-6 and Apple-7 start from the lower and the upper
connector of a card in slot 2, Apple-4 and Apple-5 from one in slot 1. Make it
the default in Preferences, Select Defaults, Start Up From.

A card works in slot 1 and in slot 2 of izlisa. In slot 3 the card's self
test fails with error 93: see `doc/plan.md`.
