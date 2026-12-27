# Xenix, Unix on the Lisa

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

Xenix was Microsoft's Unix, and the Santa Cruz Operation ported it to the
Lisa: a multi-user Unix with a shell and the commands of a Unix of 1983, on
the Lisa's ProFile, with nothing of the Lisa's desktop. This page installs
Xenix 3.0 on a ProFile from its eight diskettes, starts it and logs in.

## What you need

- **Lisa Xenix 3.0**, from
  [`Xenix_3.0_rel_1_#40067`](https://bitsavers.org/bits/Apple/Lisa/xenix_3.0_rel1.0/)
  on Bitsavers: `boot.dc42`, the boot diskette, and `disk01.dc42` to
  `disk07.dc42`, the operating system. The `devsys` and `textproc` diskettes
  next to them are the development and text processing sets, which this page
  does not install.
- **A blank ProFile**, the one izlisa makes when the file is missing.

```bash
izlisa -profile xenix.dc42 boot.dc42
```

The keyboard of the Lisa has no Control key: in Xenix, **the Apple key is
Control**.

## The boot program

1. **The ProFile is blank, and the boot ROM says so: press Apple-3**,
   Startup From, **and Apple-2** to start up from the diskette. The boot
   program of Xenix asks what to start.

   ![boot](images/xenix/boot.png)

2. **Press Shift, then type `fd(2,0)xenix` and press Return**: the kernel
   `xenix` on the diskette, `fd`, in the drive 2, the Sony. (Return alone
   starts the same.) The boot program swallows the first key pressed after
   the start: it takes the report the keyboard sends when the boot ROM resets
   it for the movement of the mouse. Shift types nothing, so it is the key to
   give it.

   ![The kernel to start](images/xenix/boot-floppy-kernel.png)

3. **Xenix starts from the diskette**, in system maintenance mode, as the
   user root. The boot diskette is a small Xenix of its own, with what it
   takes to install the rest.

   ![The boot diskette](images/xenix/boot-floppy.png)

## The ProFile

1. **Type `hdinit`.** It warns that it erases the disk: **type `y`**, and then
   **`5`** for the size of the disk, even for a 10 MB ProFile. The 10 is for
   the 10 MB Widget of the Lisa 2/10: on the Lisa 2/5 the kernel keeps to the
   5 MB of a ProFile, and with 10 making the file system fails ("mkfs: write
   error").

   ![hdinit](images/xenix/hdinit.png)

2. It makes the file system, checks it with fsck's five phases, and puts the
   boot program on the ProFile. Then it shuts the system down.

   ![The ProFile initialized](images/xenix/hdinit-done.png)

## Installing the system

1. **Take the diskette out and switch the Lisa off and on.** The boot ROM
   now starts up from the ProFile, with the boot program hdinit put there.
   It would still start the kernel on the diskette: **press Shift and type
   `pf(0,0)xenix`**, the one on the ProFile, `pf`.

   ![The ProFile kernel](images/xenix/boot-profile.png)

2. **Xenix asks whether /usr goes on a second ProFile: type `n`.**

   ![Hard disk installation](images/xenix/installation.png)

3. **Install operating system distribution: `y`.** It explains: each
   diskette of the set goes in when it asks for the next one.

   ![First floppy](images/xenix/first-floppy.png)

4. **Put in `disk01`, by dropping it on the window, and type `y`**; and so on
   up to `disk07`. Each is read with tar, file by file, and ejected.

   ![Extracting](images/xenix/extracting.png)

5. **After disk07, type `n`**, no more diskettes; and **`n`** to the
   development set and **`n`** to the text processing set. The installation is
   complete, and the system shuts down.

   ![Installed](images/xenix/installed.png)

## Using Xenix

1. **Switch the Lisa off and on**, and start `pf(0,0)xenix` from the boot
   program as before, Shift first. (Return alone does it too now: the installed boot
   program starts the ProFile's kernel.)

2. **Press Apple-D**, Control-D, to start the system normally. It asks for
   the time: **press Return** to keep it.

   ![Control-D](images/xenix/control-d.png)

3. **Log in as `root`**, which has no password yet, and **press Return** to
   the terminal type, `lisa`.

   ![Login](images/xenix/login.png)

   ![Welcome](images/xenix/welcome.png)

4. **It is a Unix.** `ls /` lists the root of the file system, `df` its free
   space, `uname -a` what system this is.

   ![Commands](images/xenix/commands.png)

5. **A file**, written with `echo` and read with `cat`:

   ```sh
   echo 'Hello from Xenix' > hello
   cat hello
   ls -l
   ```

   ![Files](images/xenix/files.png)

6. **Type `haltsys`** to shut the system down before switching the Lisa off.

   ![haltsys](images/xenix/haltsys.png)
