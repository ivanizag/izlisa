# Writing in WordStar on CP/M

[Back to the activities](README.md)

The commands are for the command line: see [what to do in the desktop and
Android applications](README.md#with-the-desktop-and-the-android-applications).

**WordStar**, from MicroPro, was the word processor of CP/M, and one of the
best selling programs of the early eighties. It showed the text on the
screen roughly as it would print, wrapped the lines as they were typed, and
did everything from the keyboard: every command is a Control key, most of
them on the left of it, where a typist's fingers already were. Its keys
outlived it, in other editors that copied them.

This page writes a letter with WordStar 3.0 on CP/M-68K for the Lisa: the
same year as LisaWrite, and the other way of doing it. WordStar was written
for the 8080, not the 68000, and runs under COM, an emulator of the 8080 for
CP/M-68K.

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

The Lisa has no Control key: in this CP/M **the Apple key is Control**, so
WordStar's ^K is Apple-K.

## Start WordStar

1. **Start izlisa with the disk**, and at `C>` **type `G:` and Return**, to
   go to the applications, **then `WS`.** WordStar says which version it is
   and how it was installed: for a Heath terminal, whose codes this CP/M's
   screen understands, and for a plain printer on CP/M's list device.

   ![WordStar started](images/cpm-wordstar/started.png)

   Then comes its menu for when no file is open. Each command is a letter.

## Write a letter

2. **Type `D`**, to open a document, **then the name `LETTER.TXT` and
   Return.** It is a new file. WordStar fills the top of the screen with
   its main menu, the Control keys of the editor, and a ruler with the
   margins; wait for it before typing.

3. **Type the letter.** At the end of a line there is no need for Return:
   WordStar takes the word that does not fit to the next line, and spreads
   the words of the full line to the right margin, as printed books are.
   Return ends a paragraph, and the `<` at the right edge marks where one
   was pressed. Here typed a word at a time:

   ![Typing in WordStar](images/cpm-wordstar/typing.gif)

   The line at the top says where the cursor is: the page, the line and
   the column.

   ![The letter](images/cpm-wordstar/letter.png)

4. **Press Apple-K, then D**, to save the file and close it. ^K is the menu
   of the commands for blocks and files, and D is *done*. Back at the menu
   with no file, *LETTER.TXT* is in the list of the files of the drive at
   the bottom.

   ![Saved](images/cpm-wordstar/saved.png)

**Type `X` to leave WordStar**, back to `G>`. The letter stays on
`cpm68klisa_software.image`.

WordStar keeps its own marks in the file, in the top bit of some letters,
so `TYPE LETTER.TXT` at the prompt shows some of them as odd characters:
the file is for WordStar to open again. WordStar's `P`, to print, sends the
letter to CP/M's list device, which on the Lisa is not connected yet.

## What next

[Programming in C on CP/M-68K](cpm-c.md) uses the same disk, and the
editors on D: include TE, a small editor with WordStar's keys.
