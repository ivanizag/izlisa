# Programming in Pascal with the Workshop

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

The Lisa Workshop was Apple's development system for the Lisa: the Office
System and its tools were written with it, in Lisa Pascal. It is not a desktop
but a command line, one line at the top of the screen with the commands of the
moment, where each command is a single key: E for the editor, P for the
Pascal compiler, L for the linker, R to run a program. Only the editor is a
window with menus, the same as the Office System's.

This page installs the Workshop on a ProFile of its own, and writes, compiles,
links and runs a program with it.

## What you need

- **The Lisa Workshop 3.0**, diskettes 1 to 6, from
  [`workshop_3.0`](https://bitsavers.org/bits/Apple/Lisa/workshop_3.0/) on
  Bitsavers: `688-0036_Pascal_Workshop_3.0_1.dc42` to
  `688-0041_Pascal_Workshop_3.0_6.dc42`. The diskettes 7 to 9 have the rest
  of the files, which this page does not need.
- **A blank ProFile**: the Workshop is a system of its own, and goes on a disk
  without the Office System. A ProFile file that does not exist is made blank.

```bash
izlisa -profile workshop.dc42 688-0036_Pascal_Workshop_3.0_1.dc42
```

The installer writes on the first diskette: keep a copy of the one from
Bitsavers.

## Installing

It is the installation of the Office System, with other diskettes: see
[Installing the Office System](installing.md) for each step.

1. **The ProFile is blank: press Apple-3**, Startup From, **and Apple-2** to
   start up from the diskette. The installer of the Workshop is there.

   ![The installer](images/workshop/installer.png)

2. **Click Install, OK** for the disk of the parallel connector, **Continue**
   to erase it, and **Don't Share**, as it will not have MacWorks.

3. **The diskette comes out, and the installer asks for the others: put in
   the diskettes 2 to 6**, each when it asks for it, by dropping its file on
   the window.

   ![Diskette 2](images/workshop/insert-2.png)

4. **It asks for diskette 1 again**, and then says the minimal Workshop is
   installed. That is the command line, the editor, the Pascal compiler and
   the linker. **Click OK.**

   ![Installed](images/workshop/installed.png)

5. **Click Finished, and then Start Up**, to start up from the ProFile.

   ![Off or start up](images/workshop/off-or-start-up.png)

## The command line

The Workshop starts with its command line. The commands are the words, and
the key to press is the capital letter of each: F, S, E, R, D, P, B and Q.
**`?`** shows the others: Assemble, Generate, Link and more.

![The Workshop](images/workshop/workshop.png)

## Writing the program

1. **Press E.** The editor asks for a document to open. **Press Return** to
   open none.

   ![Open](images/workshop/open.png)

2. **Choose Tear Off Stationery from File, and press Return**, which tears
   off a blank sheet of its paper, PAPER.

3. **Type the program:**

   ```pascal
   program Hello;
   var i: integer;
   begin
   for i := 1 to 5 do
   writeln('Hello from the Lisa ', i);
   end.
   ```

   ![The program](images/workshop/program.png)

4. **Choose Save & Put Away from File.** The sheet has no name yet: **type
   `hello` and press Return.** It is saved as `hello.TEXT`; the Workshop adds
   the extension of each kind of file by itself.

   ![Save as](images/workshop/save-as.png)

5. **Press Apple-Q**, Exit Editor, back to the command line.

## Compiling

**Press P.** The compiler asks for three files, each with what it adds to the
name in brackets:

- Input file: **type `hello` and press Return**, for `hello.TEXT`.
- List file: **press Return**, for no listing.
- Output file: **press Return**, for `hello.OBJ`.

![The compiler](images/workshop/compiler.png)

The compiler is in two parts: the first checks the program and translates it
into an intermediate code, and the code generator then makes the 68000 code of
it: 132 bytes.

![Compiled](images/workshop/compiled.png)

## Linking

The object file is not a program yet: `writeln` is in a library, IOSPASLIB,
the input and output of Pascal. **Press L**, the linker, and answer:

- Input file: **`hello`**, Return; and then **`iospaslib`**, Return; and
  then **Return** alone, to end the list.
- Listing file: **Return**, to the screen.
- Output file: **`hello`**, Return.

It reads both, takes from the library what the program uses, and writes the
program: "The output is an executable program file."

![Linked](images/workshop/linked.png)

## Running

**Press R, type `hello` and press Return.**

![Run](images/workshop/run.png)

## To go on

- The **File Manager**, F, is how the rest of the Workshop is installed from
  the diskettes 7 to 9, as the installer says at the end.
- **`?`** lists the commands that are not on the line: Assemble, Generate,
  MakeBackground, Link and TransferProgram.
