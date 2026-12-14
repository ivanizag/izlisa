# Xenix, Unix on the Lisa

[Back to the activities](README.md)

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
- **A blank 5 MB ProFile.** Xenix asks for the size of the disk, 5 or 10 MB,
  but in izlisa only the 5 MB one works: on a 10 MB ProFile, making the file
  system fails with "mkfs: write error: 16406", and I have not found out why.

```bash
izlisa -profilesize 5 -profile xenix.dc42 boot.dc42
```

The keyboard of the Lisa has no Control key: in Xenix, **the Apple key is
Control**.

## The boot program

1. **The ProFile is blank: press Apple-3**, Startup From, **and Apple-2** to
   start up from the diskette. The boot program of Xenix asks what to start.

   ![boot](images/xenix/boot.png)

2. **Type `fd(2,0)xenix` and press Return**: the kernel `xenix` on the
   diskette, `fd`, in the drive 2, the Sony. (Return alone starts the same.)

   In izlisa the boot program misses the first key pressed: press Backspace
   first, which does nothing on an empty line.

   ![The kernel to start](images/xenix/boot-floppy-kernel.png)

3. **Xenix starts from the diskette**, in system maintenance mode, as the
   user root. The boot diskette is a small Xenix of its own, with what it
   takes to install the rest.

   ![The boot diskette](images/xenix/boot-floppy.png)

## The ProFile

1. **Type `hdinit`.** It warns that it erases the disk: **type `y`**, and then
   **`5`** for the size of the ProFile.

   ![hdinit](images/xenix/hdinit.png)

2. It makes the file system, checks it with fsck's five phases, and puts the
   boot program on the ProFile. Then it shuts the system down.

   ![The ProFile initialized](images/xenix/hdinit-done.png)

## Installing the system

1. **Switch the Lisa off and on**, with the boot diskette still in. Start up
   from the diskette as before, but this time **type `pf(0,0)xenix`**: the
   kernel that hdinit put on the ProFile, `pf`.

   In izlisa, starting up from the ProFile itself, with the boot ROM, ends in
   its error 75: the boot diskette is the way in.

   ![The ProFile kernel](images/xenix/boot-profile-kernel.png)

2. **Xenix asks whether /usr goes on a second ProFile: type `n`.**

   ![Hard disk installation](images/xenix/installation.png)

3. **Install operating system distribution: `y`.** It explains: each
   diskette of the set goes in when it asks for the next one.

   ![First floppy](images/xenix/first-floppy.png)

4. **The boot diskette is still in the drive**, and Xenix doesn't eject it
   by itself. **Type `y`**: it reads it, says it is not part of the set
   ("directory checksum error"), and ejects it.

5. **Put in `disk01`, by dropping it on the window, and type `y`**; and so on
   up to `disk07`. Each is read with tar, file by file, and ejected.

   ![Extracting](images/xenix/extracting.png)

6. **After disk07, type `n`**, no more diskettes; and **`n`** to the
   development set and **`n`** to the text processing set. The installation is
   complete, and the system shuts down.

   ![Installed](images/xenix/installed.png)

## Using Xenix

1. **Switch the Lisa off and on**, put in the boot diskette, and start
   `pf(0,0)xenix` from the boot program as before.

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
