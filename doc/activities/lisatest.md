# Diagnosing the Lisa with LisaTest

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

LisaTest was Apple's diagnostics diskette for the Lisa 2, for owners and for
the service technicians. Its short test checks every board of the machine in
about forty minutes; its service level checks one module at a time, as a
technician hunting a fault did.

## What you need

**LisaTest**:
[`077-0140_lisa2_sys_dia_3.0.dc42`](https://bitsavers.org/bits/Apple/Lisa/diagnostics/077-0140_lisa2_sys_dia_3.0.dc42)
from Bitsavers.

```bash
izlisa 077-0140_lisa2_sys_dia_3.0.dc42
```

## The short test

1. **The Lisa tests itself and starts up from the diskette.** With no
   ProFile and a blank parameter memory, as a Lisa with a flat battery has,
   the diskette is where it starts. (If the startup menu shows up instead,
   press Apple-2, Alt-2, for the diskette.)

   ![The self-test](images/lisatest/self-test.png)

2. **LisaTest offers the short test or the overnight one.**

   ![LisaTest](images/lisatest/menu.png)

3. **Click Short.** **Click Test Drive** to test the diskette drive too,
   and **Continue** when it asks about the ProFile, as there is none.

   ![The diskette drive](images/lisatest/drive-question.png)

   ![The ProFile](images/lisatest/profile-question.png)

4. **LisaTest checks the CPU board, the memory boards and the I/O board.**
   It takes twenty minutes or so, most of it the memory; F5 runs izlisa at
   full speed, which makes it a few minutes.

   ![Testing the CPU board](images/lisatest/testing.png)

   ![Testing the memory](images/lisatest/memory.png)

   ![Passed](images/lisatest/passed.png)

## The service level

1. **Start again, and at the menu of LisaTest press Apple-Shift-S.** The menu bar has one menu now, Options.

   ![Options](images/lisatest/options.png)

2. **Press Apple-C** to choose a module to check, **and Apple-6** for the I/O
   board.

   ![The modules](images/lisatest/check.png)

   ![The I/O board](images/lisatest/io-board.png)

3. **Click OK.** LisaTest checks the clock, the serial ports, the diskette
   controller and the rest of the board, and ticks it.

   ![Checking](images/lisatest/io-testing.png)

   ![Ticked](images/lisatest/io-passed.png)
