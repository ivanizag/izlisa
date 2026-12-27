# Installing the Office System

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

The Lisa 2/5 came with a ProFile, an external 5 or 10 megabyte hard disk, and
the Lisa Office System on diskettes. The ProFile came blank: the first thing a
new owner did was start the Lisa from the first diskette and install the
system on it, which took five diskettes and about half an hour. From then on
the Lisa started from the ProFile.

## What you need

**The Lisa Office System 3.1**:
[`Lisa_Office_System_3.1.7z`](https://bitsavers.org/bits/Apple/Lisa/office_3.x/Lisa_Office_System_3.1.7z)
from Bitsavers, unpacked with 7-Zip or The Unarchiver. The five diskettes of
the system are `682-0096-B_Office_System_3.1_1.dc42` to
`682-0100-B_Office_System_3.1_5.dc42`.

## Installing

1. **Start izlisa with a new ProFile and the first diskette**:

   ```bash
   izlisa -profile profile.dc42 682-0096-B_Office_System_3.1_1.dc42
   ```

   `profile.dc42` doesn't exist yet: izlisa makes a blank 10 megabyte
   ProFile. The Lisa tests itself, beeps, and tries to start from the
   ProFile, as it does by default, and finds nothing there.

   ![Nothing on the ProFile](images/installing/blank-profile.png)

2. **Press Apple-3**, for *Startup From*, which lists the devices the Lisa
   can start from, **then Apple-2**, the diskette. (The Apple key is Alt.)

   ![Startup From](images/installing/startup-from.png)

   The installer starts from the diskette.

   ![The installer](images/installing/installer.png)

3. **Click Install.** The installer asks where: the ProFile on the parallel
   connector, the only one there is. **Click OK**.

   ![Where to install](images/installing/parallel-connector.png)

4. **The ProFile has to be erased first. Click Continue.**

   ![Erase the ProFile](images/installing/erase.png)

   The installer asks if the ProFile will be shared with MacWorks, the
   program that let the Lisa run Macintosh software. **Click Don't Share.**

   ![MacWorks](images/installing/macworks.png)

   The erasing takes a minute.

   ![Erasing](images/installing/erasing.png)

5. **Feed it the diskettes.** The installer copies the first diskette, ejects
   it and asks for the second. Drop `682-0097-B_Office_System_3.1_2.dc42` on
   the window of izlisa, and the third, fourth and fifth when it asks for
   them. Then it asks for the first one again, the same file: the
   installer marks it, and won't take another copy.

   ![The second diskette](images/installing/insert-2.png)

   ![Installed](images/installing/installed.png)

6. **Click OK, then Finished.** The Lisa offers to switch off or to start up
   again. **Click Start Up.**

   ![Off or Start Up](images/installing/off-or-start-up.png)

   The Lisa starts from the ProFile, to the desktop of the Office System.

   ![The desktop](images/installing/desktop.png)

## Starting from the ProFile

The Lisa keeps its settings in parameter memory, kept by a battery while it is
unplugged; izlisa keeps it in the file `izlisa_pram.bin`. Among them is the
device to start from. The Office System keeps a copy of the parameter memory
on the disk it starts from, and the diskettes on Bitsavers were made on a Lisa
that started from a ProFile on a card in its second slot: the Lisa now
believes that too, and the next time it starts it looks for a card that isn't
there, error 90. The fix is the one a Lisa owner would have made.

1. **Double-click Preferences.** The Lisa first says that it has been told of
   cards in slots 2 and 3 that aren't there. **Click OK** to each.

   ![No card in slot 2](images/installing/slot-2.png)

2. **Click Select Defaults**, and under *Start Up From*, **click "Profile,
   Parallel Connector"**. The Lisa will start up from it next time.

   ![The next time](images/installing/will-start-up.png)

   ![Select Defaults](images/installing/select-defaults.png)

3. **Click OK, then choose Set Aside "Preferences" from the File/Print
   menu.** Now F1 switches the Lisa off (it is the power switch), and `izlisa
   -profile profile.dc42` starts it from the ProFile from now on.
