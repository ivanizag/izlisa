# Programming in C on CP/M-68K

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

C came from Bell Labs with Unix, and by the early eighties it was moving to
the microcomputers. Digital Research sold CP/M-68K with a C compiler, made
by the Alcyon Corporation, and with its own assembler and linker: CP/M-68K
itself was written in C with them. Alcyon C is the C of before the ANSI
standard, the language of the first edition of Kernighan and Ritchie's
book.

This page compiles the example of the software disk of CP/M-68K for the
Lisa, and then writes a program of its own in MicroEMACS, compiles it and
runs it. [Programming in Pascal with the Workshop](workshop.md) is the same
on the Lisa's own development system.

## What you need

**`cpm68klisa_software.image`**, the software disk of
[cpm68kmac](https://github.com/ivanizag/cpm68kmac) for the Lisa: open [its
v1.2 release](https://github.com/ivanizag/cpm68kmac/releases/tag/v1.2) and
download `cpm68klisa_software.image` from its assets. It is a 10 MB ProFile
with six CP/M drives of software, and CP/M starts from it. [CP/M-68K on the
Lisa](cpm.md) has more on CP/M itself, and [Zork I on CP/M](cpm-zork.md)
on starting it from this disk.

```bash
izlisa -profile cpm68klisa_software.image
```

The Lisa has no Control key: in this CP/M **the Apple key is Control**.

## The example

1. **Start izlisa with the disk**, and at `C>` **type `E:` and Return**, to
   go to the languages, **then `TYPE HELLO.C`.** A program in C, which says
   hello and counts five squares. The disk is the same as the Macintosh's,
   and so is the example, which says so.

   ![HELLO.C](images/cpm-c/example.png)

2. **Type `TYPE C.SUB`.** Compiling a program takes five programs, one
   after another, and this file lists them, with `$1` for the name of the
   program to compile:

   - `CP68`, the preprocessor, which reads the `#include` and the other
     lines that start with `#`;
   - `C068` and `C168`, the compiler, in two passes, the second of which
     writes the program in the assembly language of the 68000;
   - `AS68`, the assembler, which makes it machine code;
   - `LO68`, the linker, which puts it together with `S.O`, the code that
     starts a program, and `CLIB`, the library of C, where `printf` is,
     into a program of CP/M, a `68K` file.

   Each step erases what the one before it left, with `ERA`.

   ![C.SUB](images/cpm-c/submit.png)

3. **Type `SUBMIT C HELLO`.** SUBMIT types the lines of `C.SUB` at the
   prompt, one after another, with `HELLO` for `$1`, as if they were typed
   by hand. It takes over a minute: the Lisa's 68000 runs at 5 MHz. **Then
   type `HELLO`**, the program just made.

   ![HELLO compiled and run](images/cpm-c/hello.png)

## A program of your own

4. **Type `D:ME FIB.C`.** ME, MicroEMACS, is on drive D:, with the editors;
   the `D:` in front runs it from there while staying on E:, where the
   file goes. MicroEMACS is a small editor in the manner of Emacs, by Dave
   Conroy. **Type the program**, which writes the Fibonacci numbers, each
   the sum of the two before it, four to a line, with Tab for the indents:

   ```c
   #include <stdio.h>

   main()
   {
   	long a, b, c;
   	int i;

   	a = 0;
   	b = 1;
   	for (i = 1; i <= 32; i++) {
   		printf("%2d %7ld   ", i, b);
   		if (i % 4 == 0)
   			printf("\n");
   		c = a + b;
   		a = b;
   		b = c;
   	}
   }
   ```

   `main()` with no type, and no `return`, was good C then. The numbers
   are `long`, of 32 bits, since they grow into the millions.

   ![MicroEMACS](images/cpm-c/microemacs.png)

5. **Press Apple-X and Apple-S, to save it, and Apple-X and Apple-C, to
   leave.** These are Control-X Control-S and Control-X Control-C, Emacs's
   keys.

6. **Type `SUBMIT C FIB`, and then `FIB`.**

   ![FIB compiled and run](images/cpm-c/fib.png)

The program stays on E: of `cpm68klisa_software.image`, as `FIB.C` and
`FIB.68K`.

## What next

The same drive has more examples, among them `WUMPUS.C`, Hunt the Wumpus,
and `TTT.C`, tic-tac-toe, and its other user areas have other languages:
`USER 1` goes to CBASIC, `USER 2` to Pascal/MT+. On drive C:, user area 10
has the sources of the BIOS of this CP/M for the Lisa and a `MAKE.SUB`,
which rebuilds CP/M itself with the same compiler.
