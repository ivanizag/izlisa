# Command line options

```
izlisa [options] [files...]
```

## The files

The files after the options are diskettes, hard disks and boot ROMs, told
apart by what is in them, and put where they belong:

| The file | Goes |
|---|---|
| a 400K or 800K diskette: Disk Copy 4.2 of that size, or bare, 409,600 or 819,200 bytes | in the drive. Only the first is in it at the start; each of the others goes in two seconds after the Lisa ejects the one before, in the order given, read from its file then, so that a file named twice comes back with what was written to it. A diskette dropped on the window forgets the ones still waiting |
| a hard disk: a bigger image, Disk Copy 4.2, bare or `.image` | on the model's own parallel port, the ProFile of a 2/5 or the Widget of a 2/10 and an XL, if no option puts a disk there; else on a 2-port card |
| a boot ROM, 16 KB | in place of the model's, as `-rom` |

A hard disk named here has to exist: a blank one is made with `-profile` or
`-widget`.

Without `-model`, the files choose it: a Macintosh disk (an MFS or HFS
volume), MacWorks XL, a hard disk it was installed on, or the boot ROM 3A
make it a Macintosh XL; `-widget` a Lisa 2/10; anything else a Lisa 2/5.
With `-model`, it is that model whatever the files, but a boot ROM of the
other kind, 3A on a Lisa or H on the XL, is refused.

Hard disks that do not fit on the model's own port go on 2-port cards in the
free slots, from slot 1, the lower connector and then the upper one; on a
2/10 and an XL, so do `-profile` and `-parallel-printer`, as their built-in
port is the Widget's.

## Images

Images are Disk Copy 4.2 (`.dc42`), whole blocks or bare, told by the file and not by
its name, and are written back to their files: work on copies. A bare diskette is only its blocks, with no tags: 409,600
bytes for 400K, as the `.dsk` images of the Macintosh, which the
Macintosh XL starts unchanged. A ProFile can also be in the format of Cameo/Aphid,
ESProFile and ArcaneByte's emulator, `.image` or `.img`: each 532-byte block
whole, its tag and then its data, from block 0 on. 5,175,296 bytes is a 5 MB
ProFile and 10,350,592 a 10 MB one. A missing `.image` is made in that format.

The Lisa needs the tags, and the Macintosh does not. A bare image with
something of the Lisa put on it, as the Office System installed, is written back
with them: a hard disk as whole blocks, and a diskette as Disk Copy 4.2.

## The model

| Option | |
|---|---|
| `-model 2/5` | a Lisa 2/5, with a ProFile on its parallel connector; the default, unless the files say otherwise (see [the files](#the-files)) |
| `-model 2/10` | a Lisa 2/10, with the 10 MB Widget hard disk inside, on the built-in parallel port |
| `-model xl` | a Macintosh XL: a 2/10 with the boot ROM 3A and the screen kit, 608 by 431 square pixels. It runs MacWorks XL, and nothing else of the Lisa |

On a 2/10 and an XL the hard disk is `-widget FILE`, made blank if the file is missing.
The built-in port is the Widget's, so `-profile` and `-parallel-printer` go on
a 2-port card in the first free slot, as `-slot1` would put them.
The Office System installs on the Widget as on a ProFile, choosing the disk on
the internal connector.

## Disks and memory

| Option | |
|---|---|
| `-profile FILE` | the ProFile on the built-in parallel port. A blank one is made if the file is missing |
| `-widget FILE` | the Widget of the 2/10 and the XL, as `-profile` |
| `-profilesize 5` | a blank ProFile of 5 MB, not 10. An image that exists keeps its size |
| `-ram KB` | 512, 1024 (the default), 1536 or 2048 |
| `-rom FILE` | the boot ROM, 16 KB; by default the model's, revision H, or 3A for the XL, downloaded if missing |
| `-serial NUMBER` | the serial number of the Lisa: eight digits, as `00100168`, or the number the Lisa OS keeps, as `$000100A8`, both as `lisainfo` shows them. `12345678` by default. The first digit is 0 to 7 |
| `-pram FILE` | the parameter memory, kept between runs: the startup disk and the preferences. `izlisa_pram.bin` by default; `-pram ""` starts blank each time, as with a flat battery |

With a blank ProFile the boot ROM stops with error 84: press Apple-3, Startup
From, and Apple-2 for the diskette.

The Office System diskettes on Bitsavers carry the settings of the Lisa they
were made on, which started up from a card in slot 2. After installing, choose
the ProFile on the parallel connector in Preferences, Select Defaults, Start Up
From, or the next start stops with error 90.

### What a disk or a parameter memory has

`lisainfo` tells what is in a parameter memory: the startup device, the
preferences and the devices configured. It reads a file of `-pram`, and also
the copy the Lisa OS keeps in the volume header of its disks, which it puts
back when the memory has lost its battery. A disk the OS formatted has the
memory of the Lisa it was formatted on, and the installer copies the copy of
its diskette to the ProFile.

It is a program of its own, beside izlisa in the archive of the releases after
0.4.0; with the sources, `go run ./frontend/lisainfo`. [What is on a Lisa
disk](activities/lisainfo.md) goes through its use.

```
lisainfo izlisa_pram.bin lisa.image disk.dc42
```

```
lisa.image
In the volume header of the hard disk "AOS 3.0", block 46.
On the Desktop it is "Disk".
Formatted on the Lisa 12345678 ($007BB26E), izlisa's by default.
The copy the Lisa OS keeps, of the Lisa 12345678 ($007BB26E), izlisa's by default.
Valid: the checksum and the version are right.

  Version                4
  Time stamp             $0659
  Start up from          7, slot 2, the upper connector of a 2-port card
  Contrast               1, dimmed 4 (0 to 15)
  ...

  Devices configured: 7
    #2       2 Port Card (driver 34), on the card in slot 2
    #11      Profile (driver 35), on the parallel port
    ...

  Protected against copying:
    {T3}obj          opens only on the Lisa 12345678 ($007BB26E), izlisa's by default
    ...
```

For a disk it also tells its name on the Desktop, as under its icon. The name
in the volume header is another one, "AOS 3.0" on every disk the Desktop
initializes. A disk the Office System has not used, such as the Workshop's
diskettes, has no name on the Desktop.

With `-list` it also lists all that is on each disk:

```
lisainfo -list LisaCalc.dc42
```

```
  On the Desktop, what the Lisa shows when you open this disk:
    Name                                 Blocks  Created           Kind
    Clipboard                                                      clipboard
    LisaCalc – 3.0                                                 diskette
      LisaCalc                               99  1984-04-08 03:14  tool 3
      LisaCalc Examples                       9  1984-06-15 14:55  folder
        Getting Started                       9  1984-06-15 14:56  LisaCalc stationery pad
      LisaCalc Paper                             1984-06-15 14:55  LisaCalc stationery pad
    Wastebasket                                                    wastebasket

  System files, how the Lisa stores it: 13. 642 blocks free of 800.
    Name                                  Bytes  Modified          Belongs to
    {!CATALOG}                             2560  1984-06-15 15:30
    {!CATALOG}$R                            512  1984-05-31 17:08
    {!SaveDesktop}                           14  1984-06-15 15:30
    {D109T3}                               4096  1984-06-15 14:56  Getting Started
    {F108}                                    0                    LisaCalc Examples
    {T3}CircleBox                           512  1984-06-15 14:54  LisaCalc
    ...
```

First, what the Desktop shows of the disk, with what is in each folder, and
then the system files the Lisa OS stores it in, with the size in bytes and when
each was last modified. A document or a tool is one icon but several files:
`{T3}` starts the names of the files of the tool 3, LisaCalc, `{D109T3}` those
of its document 109, and `{F108}` those of the folder 108, and the last column
says what they belong to. The disks of the Workshop have nothing on the
Desktop. A disk with no Lisa file system, such as one of the Macintosh or
Xenix, can't be listed.

It also tells the serial numbers it carries: of the Lisa that
formatted it, of the Lisa its copy of the memory is of, and of the Lisa each
file protected against copying opens on. The tools of the Office System are
protected so: the file of a tool on its diskette, such as `{T3}obj` for
LisaCalc, is a master. Its first copy asks "The Lisa is about to make the
first copy..." and ties the master to that Lisa, and every copy then opens
only on it: on another Lisa, "This copy of the tool is not licensed for use on
this Lisa". A tool with no protected file, such as LisaWrite 3.1, copies and
opens anywhere. izlisa's Lisa has the
serial number 12345678, so a hard disk installed on a real Lisa has its tools
tied to another number, and the OS will not open them: "this copy of the
LisaCalc tool is not licensed for use on this Lisa". Start izlisa with
`-serial` and that Lisa's number, which `lisainfo` shows for the tools, and
they open.

It also tells a disk left in use, when the Lisa stopped without shutting
down: started from it, the Office System first shows "The startup disk was in
use when the Lisa failed". Closing izlisa's window shuts the Lisa down, but
stopping the headless frontend, or a crash, leaves the disk so.

The OS puts the copy on its startup disk back only when the memory is not
valid. When the memory is valid but the copy's time stamp or serial number
differs, it writes the memory over the copy. A disk with no Lisa file system, such as one of
MacWorks XL, has no copy.

## The keyboard

| Option | |
|---|---|
| `-keyboard us` | the keyboard the Lisa has, by its keycaps: `us` (the default), `uk`, `de` German, `fr` French, `it` Italian, `es` Spanish and Latin American, `se` Swedish, `dk` Danish, `nl` Dutch, `ch-de` Swiss German, `ch-fr` Swiss French, `ca-fr` French Canadian |

The keyboard tells the Lisa what it is when it starts, and the system types
the characters of its keycaps: with `-keyboard de`, the key of Y types z, and
the keys right of L type ö and ä. The keys of the computer are where they are
on the Lisa's keyboard, whatever they print, so the keyboard of the computer
is best the same as the Lisa's. The boot ROM's messages are in German with
`de` and `ch-de`, in French with `fr` and `ch-fr`, and in English, French and
German with the other European keyboards.

All but `us` have the European keyboard of the Lisa, with one key more than
the US one: `<` `>`, left of Z, which is that key of an ISO keyboard. Its
Return is two rows tall, and the key left of it is the backslash key of the US
keyboard. The keyboard under the screen has that shape, and shows what the keys
of the chosen keyboard type.

On the Macintosh XL, the boot ROM 3A speaks the keyboard's language too, but
MacWorks XL types the US keyboard's characters only with `us`: with the
European keyboards most keys type nothing, and others the wrong character.

## Serial ports

`-serial-a` and `-serial-b` say what is on each port:

| Value | |
|---|---|
| `file:PATH` | keeps what the Lisa sends |
| `tcp:HOST:PORT` | connects to a server, both ways |
| `listen:ADDRESS` | waits for a connection, both ways |
| `imagewriter[:PREFIX]` | an ImageWriter, see below |

The Office System uses a port once Preferences, Connect Devices, has a Serial
Cable on it; LisaTerminal then talks through it.

## Expansion slots

`-slot1`, `-slot2` and `-slot3` put Apple's 2-port parallel card in a slot,
with what is on each of its connectors:

```
izlisa -profile a.dc42 -slot2 parallel,lower=profile:b.dc42,upper=imagewriter:page
```

Its ROM is downloaded the first time, or given with `-cardrom FILE`. The card
works in slots 1 and 2; in slot 3 its self-test fails with error 93, as the
card's own code would on a real Lisa (see [the plan](plan.md#expansion-slots)).
An installed Office System is told about its cards in Preferences, Connect
Devices.

## Printers

An ImageWriter prints each page as a PNG file, `PREFIX_001.png` and on
(`izlisa_page_001.png` without a prefix). It goes:

- on a serial port, with `-serial-b imagewriter:PREFIX`;
- on a connector of the 2-port card, with `upper=imagewriter:PREFIX`;
- on the built-in parallel port, in place of the ProFile, with
  `-parallel-printer PREFIX`.

The Office System prints to it once Preferences, Connect Devices, has an
Imagewriter on that port. [Printing](activities/printing.md) shows it.

## Speed

izlisa runs at the speed of a real Lisa, and F5 switches full speed on and
off. Three waits run at full speed by themselves: the boot ROM's memory test at
every start, the typing of a pasted text, and the shutdown for a closed window
(see [the controls](controls.md#the-emulator)).

| Option | |
|---|---|
| `-noaccel` | the memory test, a paste and the shutdown at the speed of a Lisa too. Only for the window: the headless frontend has no speed to keep, it runs as fast as it can |
| `-mouse follow` | the pointer of the Lisa [follows the computer's](controls.md#the-lisa), with no click to give it the mouse. `capture` is the default. Only for the window too |
| `-noleds` | no [lights of the disks in use](controls.md#the-emulator) on the screen. Only for the window too |

## Debugging

`-trace` traces every instruction. The [headless frontend](headless.md) has
more: a disassembler, screenshots and scripts.
