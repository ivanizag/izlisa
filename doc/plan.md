# izlisa implementation plan

An Apple Lisa emulator in Go, built on [iz68000](https://github.com/ivanizag/iz68000) and
following the structure and conventions of izmac.

## Scope

- **Machine**: Lisa 2/5: boot ROM revision H, 1 MB RAM (512 KB to 2 MB), one 400K Sony
  drive, a ProFile hard disk on the parallel port. Or, with `-model 2/10`, the Lisa 2/10:
  the same with the Widget inside on the parallel port (see Widget). Or, with `-model xl`,
  the Macintosh XL: a 2/10 with the boot ROM 3A and the screen kit (see Macintosh XL).
- **Later models**: the Lisa 1 and its Twiggy drives are out of scope for now.
- **Floppy, keyboard and serial number**: emulated at the level of their protocols, not by running the
  6504 and COPS firmware.
- **Timing**: instruction level, driven by the scan line, as in izmac.
- **Pure Go**, headless frontend first, then ebiten. Nothing is imported from izmac, a
  separate project that is never modified: what izlisa takes from it is copied in. The
  6522 (`component/mos6522.go`) and the audio stream (`audio/`) unchanged, the 8530
  (`component/scc8530*.go`) with changes for the Lisa, and the key layout types
  (`frontend/shared/lisalayout/keys.go`).

## Sources

The authority is the boot ROM listing when it and the manual disagree: the listing is
what actually runs.

- *Lisa Hardware Manual*, September 1982 draft, bitsavers
  `pdf/apple/lisa/hardware/Lisa_Hardware_Manual_Sep82.pdf`.
- *Lisa Boot ROM Asm Listing*, revision H, bitsavers
  `pdf/apple/lisa/firmware/Lisa_Boot_ROM_Asm_Listing.TEXT`. CR line endings.
- *Lisa Boot ROM Manual* V1.3, February 1984, for revision H.
- LisaEm (`github.com/arcanebyte/lisaem`), `src/storage/profile.c` and
  `src/lisa/io_board/floppy.c`, read for protocol facts the ROM doesn't exercise: the
  ProFile's replies and spare table, and the floppy controller's shared RAM bytes beyond
  the ROM's. No code was copied.
- Lisa Office System 3.1, bitsavers `bits/Apple/Lisa/office_3.x/`, a `.7z` with a Disk
  Copy 4.2 image of each diskette (682-0096-B to 682-0100-B are Office System 1 to 5).
- The ROM chips, bitsavers `bits/Apple/Lisa/firmware/`: `341-0175-H.BIN` (high bytes)
  and `341-0176-H.BIN` (low bytes). Also there: the I/O board 6504 ROM `341-0290-B`
  (revision A8), the video state ROMs in `video/`, and the ROM H sources as disk images.

## Hardware notes

### Clocks

| Quantity | Value |
|---|---|
| Dot clock | 20.375 MHz |
| CPU clock | 5.09375 MHz (dot clock / 4) |
| Line | 896 dots = **224 CPU cycles**, 720 dots visible |
| Frame | **379 lines**, 364 visible, 15 of vertical retrace |
| Frame rate | 60.0 Hz (84896 cycles) |

The VIAs run on the 68000's E clock, CPU/10, about 500 kHz (Hardware Manual, signal E; the
parallel card's manual says the same of the Lisa's own port).

**The 2/10's "fast timers".** The floppy controller's ROM version tells the boot ROM which
I/O board it is on (`SETTYPE`): bit 7 a Lisa 2, bit 5 "slow timers", bit 6 "fast timers",
neither the 2/10 ("internal disk with fast timers"). `$A8` is the 2/5, `$88` the 2/10.
The 2/10's two VIAs count at CPU/4, 1.27 MHz, and the processor's accesses to them are in
step with that clock; the expansion cards' VIAs stay on the E clock. LisaTest has a copy
of its I/O board check for each: the 2/10's counts 2.25 times as many timer periods of the
same count to each of its times (a tenth of a second is 230 periods of 500 counts, against
100), and passes with CPU/4, as does its VIA check with the accesses so. LisaEm clocks
them at CPU/4 too when the ROM version has no "slow timers" bit. The ROM's `TONE` adds
only a quarter to its counts on such a board, so the boot beep is 1890 Hz on the 2/10,
against 937 on the 2/5. Not confirmed on a real 2/10.

**E clock.** The VIAs are 6800 peripherals: the 68000 accesses them in step with the E
clock, so an instruction that touches one ends on an E clock edge, a multiple of 10
cycles, and then at the next machine cycle. LisaTest's VIA check times each timer with a
loop that reads the VIA, and wants 80 cycles a time round it, in a narrow window; without
the wait it is 76.

**I/O cycles** take one machine cycle more than a memory cycle, counted once for a word: an
odd byte right after its even byte in the same instruction is the same bus cycle. LisaTest
times a frame with a loop that reads the status register, and wants 2121–2125 times round.

**Bus timeout.** An access that nothing answers stalls the processor for 64 µs (326 cycles)
before the bus error, and sets status bit 3 until the memory error latch is read. LisaTest
checks both.

**Wait states.** The CPU and the video take turns on the memory, 400 ns each, and "all
instructions execute in multiples of 800 nsecs" (Hardware Manual, 1.3): every instruction's
cycles are rounded up to a multiple of 4. With it the ROM's TONE delay loop takes 2,532
cycles a count, 0.497 ms, its comment's "about .5 msec", and the boot menu's beep lasts the
125 ms the ROM counts on (104 ms without).

**Double bus fault.** A halted 68000 resets the Lisa, as the reset button does (Boot ROM
Manual, 2.1): the MMU registers survive, setup mode comes back, the ROM runs. The Office
System restarts the Lisa this way ("Start Up" after installing): it puts `$FFFFFFFF` in the
address error vector and clears a long at an odd address.

The odd vector is a double fault of its own: the 68000 fetches from the handler as part of
the exception. iz68000 does so since its PR #3; before, it jumped to the odd address, and the
Office System only halted once the frames it pushed again and again left mapped memory.

### MMU

128 segments of 128 KB (address bits 23–17), 512-byte pages, 2 MB physical space. Each
segment has a 12-bit origin (SOR, in pages) and a 12-bit limit (SLR): access control on
bits 11–8 and the length in two's complement on bits 7–0. Four contexts: supervisor
accesses always use context 0, user accesses use the one SEG1/SEG2 select.

| SLR 11–8 | Meaning |
|---|---|
| 0100 | RAM, read-only stack |
| 0101 | RAM, read-only |
| 0110 | RAM, read/write stack |
| 0111 | RAM, read/write |
| 1001 | I/O space |
| 1100 | Invalid (bus error) |
| 1111 | Special I/O (ROM; MMU registers in setup mode) |

The length counts up for a normal segment ($00 = 128 KB, $FF = one page) and down from the
top for a stack ($FF = 128 KB, $00 = last page). The edge cases still need checking against
real software.

**Setup mode** is on at power-up. In setup mode, logical address bit 14 decides:

- set: the access goes through the MMU as usual (that's how the ROM reaches $FCxxxx);
- clear, with bit 15 clear: the boot ROM, in every segment (the reset vectors at 0 come
  from here: SSP $480, PC $FE00F6);
- clear, with bit 15 set: the MMU registers of the segment in bits 23–17. Bit 3 set is the
  origin, bit 3 clear the limit; the manual's figure has them the other way round. They are
  read and written through context SEG1/SEG2, which is how the ROM loads contexts 1–3.

The ROM's initial map: segments 0–7 RAM ($700), 126 I/O at $FC0000 ($900), 127 special
I/O at $FE0000 ($F00). Physical RAM is centred on the 1 MB boundary: 1 MB occupies
$080000–$17FFFF.

### I/O space (offset within the I/O segment, $FCxxxx)

| Offset | Device |
|---|---|
| $0000–$BFFF | Expansion slots 1–3, 16 KB each |
| $C001–$C7FF | 6504 floppy controller shared RAM, 1 KB on odd bytes; battery-backed parameter memory at $C181–$C1FF |
| $D200–$D3FF | SCC, channel B control at $D241 (A ctl +2, data +4); A11–A9 = 001 select it, see SCC |
| $D01C | Contrast latch |
| $D901 | Parallel port VIA, registers every 8 bytes |
| $DD81 | Keyboard COPS VIA, registers every 2 bytes |
| $E000–$E01E | Control latch, see below |
| $E800 | Video address latch: bits 5–0 select the 32 KB page; bit 7 is the LED |
| $F000 | Memory error address latch |
| $F801 | Status register, active low: bit 0 soft error, 1 hard (parity) error, 2 vertical retrace, 3 bus timeout, 4 video bit, 5 csync, 6 inverse video |

**Video bits of the status register,** which LisaTest's CPU board check samples:
- **Composite sync** (bit 5) is horizontal sync XOR vertical sync. Horizontal sync is cycles
  184–204 of each line, vertical sync lines 364–367 (the first 4 of the retrace).
  LisaTest samples it every 16 cycles and counts 380 rising edges a frame; a gap shorter
  than 16 cycles on either side of the pulse loses edges.
- **Video data** (bit 4) is the pixel being drawn: pixel 4×c of the line before cycle 180,
  the last pixel of the line until the end of horizontal sync, then the first pixel of the
  next row. Row 0 is the 16th line after the retrace starts. LisaTest draws stripes and
  reads them back.

**Control latch:** any access, read or write, sets or resets a bit. Bit 1 of the address is
the value and bits 4–2 select the bit: DIAG1 $E000/2, DIAG2 $E004/6, SEG1 $E008/A, SEG2
$E00C/E, SETUP $E010/2, soft error $E014/6, vertical retrace interrupt $E018/A, hard error
$E01C/E. **SETUP is the exception:** per the ROM, $E010 turns it on and $E012 off.

**Interrupts:** 7 NMI (power fail, memory errors, keyboard reset), 6 SCC, 5/4/3 slots 1/2/3,
2 keyboard COPS VIA, 1 vertical retrace + floppy + parallel VIA. The vertical retrace
interrupt latches while it is enabled. Disabling it clears it, and the status bit 2 reads
low while it is pending.

**Screen:** 720×364, 90 bytes per line, set bit = black. The ROM's default video latch is
$2F, the top 32 KB of 1 MB. The pixels are not square, so a frontend should stretch the
image.

### Floppy controller (high level, `floppy.go`, `diskette.go`)

The CPU and the 6504 talk through the shared RAM. The byte layout and the commands are in
`floppy.go`. The CPU writes a command to byte 0, the go byte, and the controller zeroes it
when it takes the command. Function `$81` reads, writes, formats or ejects with the drive,
side, sector and track in bytes 2–5. The tag and the data go through the buffer at
`$1F4` (12 + 512 bytes).

- **The Lisa 2's Sony is drive `$80`**, the "lower" drive (boot device 1, Command-2). The
  manual's names for the drives are the other way round from the ROM's.
- **Interrupt status** is at byte `$2F` per ROM H; the manual says `$FCC07F`. It has one
  nibble per drive, the high nibble for `$80`: disk in place, button, function done, and
  bit 3 set when any of the others is. The mask has bit 3 of each nibble. While an enabled
  nibble has bit 3 set, FDIR is high: VIA1 PB4 and interrupt level 1.
- **Self-test results** left in the shared RAM: ROM version `$A8` (Lisa 2; `$88` is the
  2/10), drive type 1 (one Sony), self-test result 0. **DSKDIAG** (VIA2 PB6) is high while
  the controller can take a command.
- **Images:** Disk Copy 4.2 with tags, or bare 400K/800K data. 400K is 80 tracks with 12,
  11, 10, 9 and 8 sectors per zone of 16 tracks; 800K has both sides of each track in turn.
  Changes are written back on eject and when the emulator exits, with the DC42 checksums
  recomputed. These were checked against a real image: the checksum of the tags leaves out
  the first block's tag.
- **Shared RAM beyond the ROM's needs**, which the Office System's driver reads: `$20` is
  `$FF` while a diskette is in place and 0 after the eject; `$21` (motor) and `$23` (drive
  present) are `$FF`; `$2D` mirrors the interrupt mask and `$2E` holds the status through
  the mask. Without `$20` the loader stops with **error 10707**, "cannot initialize the
  file system volume", before reading anything with its own driver.
- **Command `$80`**, a handshake, is sent by the Office System after a diskette goes in.
  Taking it and zeroing the go byte is enough.
- **Inserting too soon after an eject** is missed by the Office System: a diskette that
  goes in a few frames after the eject is never read. Two seconds later works.
- **What LisaTest uses besides** (its "Diskette Controller Logic" check):
  - `$88` takes the go byte and leaves the controller in its ROM, deaf to the go byte
    while the processor tests the shared RAM. Writing `$69` then `$96` starts it from
    cold: its self test, with DSKDIAG low, and its results in the RAM again. `$89` loops
    until a reset (Hardware Manual, figures 6-6p and 6-6q).
  - `$84` calls 6504 code at the address in bytes 1–2, which is in the shared RAM. Its
    one routine stores to `$0419`, waits 255 × 5 6504 cycles and stores to `$0418`: it
    takes the shared RAM from the processor for that time, and LisaTest waits for the
    bus error of its next access. The 6504 is not run: a call to code that starts with
    `STA $0419` takes the RAM away for that long (the 6504 runs at CPU/2.5).
  - **On the 2/10** the controller has its I/O at `$0800`: the same routine stores to
    `$0819` and `$0818`. LisaTest's copy for it also calls a routine at `$0300` that
    stores to `$081C`, which drops DSKDIAG, and `$081D`, which raises it: low for a loop
    of 128, high for 16 × 256, low while it reads and writes a page 256 times, about half
    a second, and high; the go byte stays until it returns. LisaTest checks that the
    shared RAM keeps its contents meanwhile. After the cold start the 2/10's controller
    keeps DSKDIAG high for a while before its self test drops it: LisaTest waits 0.15 s
    and then for high, low and high. Here it is 0.3 s.
  - The go byte written at the **even** address `$FCC000`: the RAM is on the low half of
    the data bus whatever half the processor asks for, and a byte write is on both. A
    word write has its even byte first, and its odd byte overwrites it.
- **Booting from the diskette:** Command-2 at the boot menu. Keys pressed right after the
  keyboard reset are consumed by the ROM's reset scan; a key pressed after it, during the
  self test, brings the startup menu.

**CRDY** has to pulse: the system's own COPS command routine waits for CRDY to go high, then
for it to go low within some 16 reads, and starts over if it doesn't; there's no timeout.
CRDY is worked out on every read of the port: low for 224 cycles of every 877. The period
must not be in step with the CPU. With the wait states the routine's retry loop is exactly
448 cycles, two scan lines, and a CRDY low one scan line in four, as it was first, was never
seen falling: the Office System hung booting from its diskette. The real COPS runs on its
own crystal. LisaEm instead turns CRDY low every fourth read.

- **MacWorks XL's write protect check.** A routine at $0200, called with `$84`: JSR
  ReadWp ($1302 in the ROM 88, $1320 in the A8; the 88's sources on Bitsavers name it,
  and the A8 dump has it there), then LDA #0, TAX, BCS +1, DEX, STX $08, STA $06, RTS.
  The byte 8 is 0 for a diskette not protected and $FF for one protected, and MacWorks
  waits for the byte 6 to be cleared. The emulator knows the routine by its bytes.

### Keyboard COPS (high level, `cops.go`)

VIA1 lines: port A carries data both ways; CA1 means "the COPS put a byte on port A";
PB0 out (low holds the keyboard and mouse in reset); PB4 in FDIR; PB6 in CRDY (low = ready
for a command). To send a command: put it in ORA, wait for CRDY low, set DDRA=$FF, wait for
CRDY high, set DDRA=0. When the reset line is released, the COPS sends $80 and the keyboard
ID: $BF is the final US keyboard, Keytronics, and `-keyboard` sends the others
(`keyboardLayouts.go`, from LIBHW's LEGENDS: manufacturer, layout and legends). The system
picks its translation of the keycodes by the low six bits, and the ROM the language of its
messages: German for $2E/$26, French for $2D/$27, all three for the other European ones.
Commands, reset codes, mouse (`00 dx dy`) and clock (`80 Ey dd dh hm ms st`) are documented in `cops.go`.

The queue hands a byte over once the last one is read, with a gap after the read too: a
program that reads port A and then clears CA1 itself would otherwise lose a byte that came
in between. The COPS waits for the read, as the VIA's CA2 is its handshake (PCR `$09` and
`$C9`, CA2 handshake output, wired to the COPS, Hardware Manual 6.6.2): a key pressed
while the self test runs is there when the ROM scans the keyboard after its second click,
and a key down asks for the startup menu (the mouse button doesn't: the ROM keeps it for
its burn-in cycling). A reset forgets a byte left unread, and the reset report that follows
waits to be read like any other byte. The boot ROM's keyboard test (`$FE09C2`) releases the
reset, waits 1.6 s, and only then reads: without the $80 before the ID it sets bit 23 of D7
(`$FE0A4E`), the keyboard unplugged, shows its icon, and tries again some 6 s later. A COPS
that gave up on an unread $80 after 2 ms did that on every start. The ROM resets the COPS
again just before it boots and leaves that report for the system: the Office System reads
it, and Xenix's boot program sign-extends what it reads, takes the $80 for the $00 of a
mouse report, and swallows the ID and the first key pressed, judged real behaviour: the
Xenix activity presses Shift first.

### Clock (`clock.go`)

The COPS keeps the date: a year nibble, the day of the year, hours, minutes, seconds
and tenths, BCD. Apple's software counts the year from 1980; the clock starts from the
host's time with the year counted from 2020, as software patched for 2020 to 2035 does,
and then counts
emulated cycles, so stopping and setting it and its rollovers are exact. Command `0010
spmm` sets the modes, and while `s` is on, `0001 nnnn` commands write the nibbles of
`aaaaa y ddd hh mm ss t` in order, as many as are sent (Hardware Manual, figure 2-9).
`mm` 00 stops clock and timer, 01 runs the clock alone, 10 runs the timer too, which
counts down the 5 alarm nibbles in seconds and then sends the reset code `$FC`. Past the
last day of the year it goes to day 1 of the next, even from a day the year has not got:
LisaTest checks from day 366 of year 15. Command `02` reads it: `80 Ey dd dh hm ms st`.

### Serial number (`serial.go`)

`RDSERN` reads bit 15 of 112 words at $FE8000 (special I/O, address bit 15 set, setup off).
The video state PROM supplies the bits as the screen scans. That's emulated as a stream
built from a serial number that passes the ROM's checksum, restarted whenever the
vertical retrace interrupt latch is touched. `serial_test.go` decodes the stream the way
the ROM does. LisaTest decodes it otherwise: it skips the set bits it starts on, and
finds the sync from there, so a set bit just before a sync moves it. The serial number
ends each block in a clear bit for it, and `serial_test.go` decodes it both ways.

### Parity and forced errors

With DIAG2 set, writes store the wrong parity. Reading such a byte with hard error
detection enabled latches the error: NMI (level 7), status bit 1 low, and the address in
the memory error latch. Turning detection off clears it. Nothing else about parity is
emulated.

LisaTest's error logic check also wants a CPU write cycle, to memory or I/O, to raise a
soft error with DIAG1 set (status bit 0) and a hard error with DIAG2 set, each if its
detection is enabled; both are NMIs. The **error latch** holds address bits 6–20 in its
bits 1–15; bit 0 tells a video cycle (1) from a CPU one. The address is that of the last
memory cycle.

### SCC

A copy of izmac's SCC in `component/`. Its offsets are B ctl +0, A ctl +2, B data +4, A data +6. The
copy adds what the ROM's test needs: local loopback (WR14 bit 4), and WR2 shared by both
channels, with RR2 of channel A returning it unmodified.

**Decoding.** The chapter 2 map gives the SCC $D000–$D3FF, but 6.4.1 says A11–A9 = 001
select it: $D200–$D3FF, as LisaEm has it. It matters: the Office System writes the
contrast latch at $D01C with a MOVE.L, and from $D000 its last byte, at $D01F, landed in
the data register of channel A. The chip is on the low byte of the bus, so the even byte
of a word access reaches nothing.

**Clocks.** PCLK is the I/O board's 4MHz, and the RTxC of channel B a 3.6864MHz
oscillator (6.4.1, 6.4.3), as the manual's time constants say: TC(A) = 4,000,000/(2 ×
baud) − 2 and TC(B) = 3,686,400/(2 × baud) − 2. The Office System sets channel B from
PCLK all the same (WR14 = 3, TC 11 for 9600 baud), and the chip counts whichever WR14 asks.

**The asynchronous receiver** (`component/scc8530Async.go`). Bytes from the host wait on
the wire and come into a FIFO of three at the baud rate; a fourth while it is full is an
overrun (RR1 bit 5, cleared by Error Reset). It interrupts as WR1 says, on the first
character (rearmed by Enable Int on Next Rx Char) or on all, and comes before the
transmitter of its channel in RR2 and RR3. CTS is in RR0 bit 5, its transitions an
external status interrupt when WR15 bit 5 asks. In local loopback the bytes sent come back
and don't leave, so a printer doesn't print the boot ROM's 256 test bytes.

**The host side** (`serialPorts.go`). `-serial-a` and `-serial-b` take `file:PATH`
(what the Lisa sends, appended), `tcp:HOST:PORT` or `listen:ADDRESS`; with something
there, DCD is up. CTS stays down: the Office System's printer driver takes it up as the
printer asking to wait and sends nothing. Bytes from the host go on the wire once the chip has taken the
ones before.

**The Office System.** A port is used only once Preferences, Connect Devices, says what is
on it: LisaTerminal on a port with "Nothing" doesn't touch the chip. With a Serial Cable
on Serial B, LisaTerminal (Setup, Computer Compatibility: Serial B, 9600, On-Line) sends
what is typed and shows what comes in; its driver enables the receive interrupt on all
characters (WR1 $17).

### ProFile (high level, `profile.go`, `image.go`)

The ProFile hangs off VIA2, the parallel port: data on port A, and on port B OCD (PB0, low
when a drive is connected), BSY (PB1, low while busy, also on CA1), ENABLE (PB2, low),
DIR (PB3, high when the data goes to the Lisa) and CMD (PB4, low to call the drive). VIA1
PB7 low resets it. Bytes go one per strobe through register 1 of the VIA; register 15
reads the bus without a strobe, which is how the ROM reads replies.

- **A conversation:** the Lisa lowers CMD; the drive goes busy and puts a reply on the bus
  (`$01` when it waits for a command). The Lisa answers `$55` and raises CMD; anything else
  sends the drive back to waiting. After a short busy time, the drive takes what the reply
  announced:
  - `$01`: the six bytes of a command: command (0 read, 1 write, 2 write and verify), block
    (3 bytes), retry count, sparing threshold. Lowering CMD again gets the reply
    command + 2.
  - `$02`: a read. The Lisa reads 4 status bytes, the 20-byte tag and 512 bytes of data.
  - `$03`/`$04`: a write. The Lisa sends 20 + 512 bytes; lowering CMD gets `$06`, and after
    the `$55` the drive writes and the Lisa reads the 4 status bytes.
- **Busy times** (LisaEm's): 100 µs after a handshake, 1 ms for a read or a write.
- **Block `$FFFFFF` is the spare table**, starting right after the status: name
  `PROFILE` padded to 13 bytes, device number 0 (5 MB), firmware `$0398`, the block count
  (3 bytes, `$2600` for 5 MB), `$0214` (532 bytes a block), 32 spares, 0 in use, 0 bad, and
  `$FFFFFF` ending the empty lists. The Office System reads it before anything else.
- **The 10 MB ProFile** has the same protocol, 19,456 blocks (`$4C00`), the name
  `PROFILE 10M` and device number `$000010` (LisaEm's `profile.c`). Any image larger than
  5 MB answers as one, with its own block count. A blank ProFile is made as a 10 MB one
  unless `-profilesize 5`.
  Checked: the Office System 3.1 installer initialises a blank 10 MB ProFile, writing every
  one of its blocks, installs onto it, and it boots to the desktop.
- **Status bytes:** byte 3 bit 6 is set for a block out of range. Otherwise all zero.
- **Images:** Disk Copy 4.2 with 20-byte tags, or bare data (`image.go`, shared with the
  diskettes); or whole 532-byte blocks, tag then data, as Cameo/Aphid and
  ESProFile keep them, told by the size of the file and not by its name. A missing file is made as a blank 10 MB image, or 5 MB, a `.image` if
  so named. Written back when the emulator exits, in the format it was read in, but for
  a bare one that now has a Lisa volume, which is written with its tags.
- **The ROM's view:** `CHKPROFILE` sends `$00` instead of `$55` on purpose, to reset the
  drive. With a blank drive the default boot stops with **error 84** (no `$AAAA` boot tag
  in block 0), as a real Lisa would.

### Widget (`widget.go`, with `profile.go`)

The 10 MB hard disk inside the Lisa 2/10, on the built-in parallel port, emulated from
Apple's Widget Firmware Specification 2.0 (May 1984) and the source of its firmware,
revision 1-A.4.4 (`widgetsrc.zip`), both on Bitsavers under `pdf/apple/disk/widget/`.

- **Handshake:** the ProFile's. It takes the ProFile's three commands too.
- **Its own commands:** a first byte whose high nibble is the kind (1 diagnostic, 2
  system) and low nibble how many bytes follow; the instruction; parameters; a check byte,
  the ones' complement of the sum. Each has its own reply (`DEFS2`): Read ID `$02`, Read
  Controller Status `$03`, Read Spare Table `$0F`, System Read `$22`, System Write `$23`
  and `$27` after the last block. The other diagnostic commands reply the instruction + 2
  and do nothing.
- **System read** of n blocks: after each but the last, CMD falls again for another `$22`
  and the next block; after the last, the `$01` of a drive waiting.
- **System write** of n blocks: the first block follows the command with no handshake
  (the firmware keeps the command 7 bytes before its write buffer, `Cmnd_Ptr`); then each
  block is sent and CMD falls for a `$23`; after the last, `$27`, then the status.
- **Identity**, Read ID or the ProFile read of `$FFFFFF`: `DeviceParams` of a Widget-10:
  "Widget-10", device `$0001` `$00`, firmware `$1A44`, `$4C00` blocks, 532 bytes, 514
  cylinders, 2 heads, 19 sectors, 76 spares possible.
- **Spare table**, raw: as `Init_SprTbl` leaves it after a format: the password, the
  table's two copies at the blocks `$1955` and `$32AA` as spares 25 and 50, the sector map,
  the checksum. The Office System reads it before installing and refuses ("could not write
  to the disk") when it is zeros. Format offset and interleave are guessed, 0 and 1.
- **Read Controller Status** 5, the state registers: self-test passed, the drive ready.
  The others are zeros but the standard status.
- **Checked:** the Office System 3.1 installs onto a blank Widget from the five diskettes
  (the installer erases it with 127-block system writes), starts from it, shows it as the
  Internal Hard Disk, and switches off and on cleanly; LisaTest passes the Builtin Hard
  Disk, with CPU, memory and diskette drive. The 2/5 installs and starts on a ProFile as
  before.
- **LisaTest** passes its short test on the 2/10, the Builtin Hard Disk too: the I/O board
  check needed the VIAs at CPU/4 and the controller's routines of the 2/10 (see Clocks and
  Floppy controller).
- **The startup menu** with an installed Widget: a key pressed during the self test, as on
  the 2/5.

### Macintosh XL (`video.go`, `rom.go`)

- **The boot ROM 3A** is 341-0347-A for the high bytes and 341-0346-A for the low ones;
  merged, its version at $3FFC reads `$03 $41`, "3A", and its checksum `$D905`, as
  LisaEm's `has_xl_screenmod` reads them. It is downloaded by `DownloadRom3A`.
- **The screen kit** is a new video state PROM, 341-0348-A for the Lisa's 341-0229-A,
  and a change to the CRT's deflection: 608 by 431, 76 bytes a line, 32756 bytes. The
  PROMs, on Bitsavers' `firmware/video`, are 256 bytes, 4 blocks of 64 by the video
  address bits 15 and 9; each address a word time, 4 CPU cycles. Bit 0 ends the line,
  bit 2 fetches a word, bit 4 low is the horizontal sync, bit 1 low the vertical one,
  bit 3 ends the frame. Stepping them: the Lisa's line is 56 word times, 45 shown, the
  sync in the 46th to 50th, and 371 lines a frame to the end mark, 364 shown and the
  vertical sync for 7; the XL's 48, 38 shown, the sync in the 39th to 42nd, 437 lines,
  431 shown and the sync for 6. The Lisa's real frame is 379 lines, which LisaTest
  counts, 8 more than the PROM's end mark; the XL gets the same 8 more, 445 lines of 192
  cycles, 59.6 frames a second against the Lisa's 60.0. MacWorks does not count them.
  The speaker's samples stay one a Lisa line, 224 cycles.
- **MacWorks XL** asks the floppy controller if the diskette is write protected with a
  routine of its own that calls ReadWp in the controller's ROM (see Floppy controller):
  without it, it waits forever with the happy Mac on the screen.
- **The mouse** under MacWorks moves the pointer a pixel for a count both ways, and the
  Mac doubles a move of more than a few counts in a tick: the operator moves it 2 counts
  a frame each way on the XL.

### Speaker (`speaker.go`)

The tone is VIA1's shift register shifting out free running under timer 2
(ACR mode 4): the byte rotates out on CB2, `$0F` a square wave with a period
of 16 timer edges, each edge T2L+2 VIA cycles. The volume is VIA1 PB1–PB3
into a 3-bit DAC. Any other shift mode is silence, which is how the ROM's
TONE ends a beep. One sample a scan line (22,740 Hz), the average of the
speaker over the line.

The boot menu's beep (SQUAWK: `$20`, 250 counts, volume 4) records at 933 Hz,
as the timer gives, and lasts 125 ms, as the ROM counts on (see Clocks, wait
states).

### Parameter memory (`pram.go`)

The battery-backed top of the floppy controller's shared RAM: `$FCC161`–`$FCC1FF`,
indexes `$B0`–`$FF`, 80 bytes. `$FCC161`–`$FCC17F` is the boot ROM's own area;
`$FCC181`–`$FCC1FF` is the system's, 32 words whose checksum (add, rotate left, total
0) the ROM checks with `CHKPM`. `DVCCODE`, `$FCC189`, has the startup device in its high
nibble: 0 or 2 the hard disk on a Lisa 2, 1 the Sony, 3–4 slot 1, 5–7 slot 2, 8–10
slot 3. With a bad checksum the ROM boots the ProFile if one answers, else the floppy.

It is kept in `izlisa_pram.bin`, or the file `-pram` names; `-pram ""` starts with
a blank memory each time, as with a flat battery. Blank is all `$FF`. Zeros would pass
the checksum and say device 0, which the ROM boots as the ProFile but writes to
`BOOTDVCE` as 0. Xenix's boot code reads the ProFile through the ROM only when
`BOOTDVCE` is 2; otherwise it calls a read routine it expects on the stack, and it
stopped with error 75.

**The Office System keeps a copy of the parameter memory on its startup disk** and puts
it back at every start. The Office System 1 diskette on Bitsavers has the copy of the
Lisa it was made on (at byte `$3926` of the DC42), and the installer copies it to the
ProFile. That Lisa had a 2-port parallel card in slot 2 and a Priam card in slot 3,
and started up from a ProFile on the upper connector of the slot 2 card: `DVCCODE`
`$71`, boot id 7. So a fresh install, with the memory kept, fails its next start with
error 90, no card in the slot, as a real Lisa would. Preferences shows the same: it
first warns twice that it was told of cards in slots 2 and 3 that are not there.

The fix is the one a user of that Lisa would make: in Preferences, Select Defaults,
Start Up From, choose Profile on the Parallel Connector. That writes `DVCCODE` `$21`
to the memory and to the copy on the ProFile, so the right setting comes back even
with a blank memory. Done on `los31-installed.dc42`: the next start, with the memory
kept, goes to the desktop from the ProFile, and the memory is not written again.

How it was found: a watch on the physical byte the OS copies to `$FCC189` showed it
was written by the ROM's ProFile read loop (`READIT`, `$FE2032`), called by the OS.
The headless script has `dclick=`, `drag=` and `png=` steps for this kind of work.

### Expansion slots

Empty: an access to `$FC0000`–`$FCBFFF` is a bus error, as nothing answers. The ROM
tells a missing card (error 90) from a card with a bad ID (91) by it.

**The 2-port parallel card** (`card.go`, `parallel.go`). `-slot1`, `-slot2` and `-slot3`
take `parallel`, with `lower=profile:FILE` and `upper=profile:FILE` for its connectors.
Its ROM is Bitsavers' `firmware/341-0193-A.BIN`, 2Kb, fetched like the boot ROM. In
its slot, on the odd bytes:

| Offset | |
|---|---|
| $0000–$1FFF | the ROM, byte i at 2i+1 |
| $2000–$27FF | the VIA of the lower connector, "connector 1" to the Office System, boot ids 3/6/9 |
| $2800–$2FFF | the VIA of the upper connector, boot ids 4/7/10 |

The ROM's first words are the id, `$E002` (bootable, with a status routine), and a word
count; the boot ROM's RDIOSLT loads the program at `$1FFFC` with its checksum, calls the
status routine at `$20000` and boots at `$20002` with the boot id in D0. The program
works out its interrupt level from the slot's address (5, 4, 3 for slots 1, 2, 3, as
the hardware manual and LisaEm have them), tests both VIAs' registers, and times the
upper VIA's T1 and T2 against a table with their interrupts. Its boot code drives the
ProFile as the built-in port does (PB0 OCD, PB1 BSY, PB2 enable, PB3 direction, PB4
command, data on port A), with no reset line and no DSKDIAG.

Each connector is a `parallelPort`, the same as the built-in one: a VIA and a
`parallelDevice` on its cable. Accesses to the card's VIAs wait for the E clock as the
I/O board's do, and its VIAs are ticked with them.

Checked: the boot ROM accepts the card in slots 1 and 2, and the Office System boots
from either connector there; with the built-in ProFile booting, a blank one on slot 2's
lower connector is offered for initializing as "slot 2, connector 1". The startup menu's
keys are not the boot ids: ⌘4/⌘5 for slot 1, ⌘6/⌘7 for slot 2, ⌘8/⌘9 for slot 3. An
installed system remembers which slots have which cards in Preferences, and stops with
error 10738 when it boots from a card it was not told about.

**Slot 3 fails.** In slot 3 the card's status routine returns 2 and the boot ROM shows
error 93: the routine starts a T1 interrupt and lowers the mask to 3 with `MOVE #$2300,SR`,
which keeps out the level 3 of slot 3, so its handler never runs. The card's code, the
hardware manual and LisaEm agree on level 3 for slot 3, and Apple's card manual says the
card goes in slot 2 or 3. A 68000 takes an interrupt only above its mask, though, so a
level 3 interrupt can't get past `#$2300`. The card's code picks its vector from the
slot's address: $74, $70 and $6C, the autovectors of 5, 4 and 3. With this card ROM,
341-0193-A, the status check can't pass in the slot at $FC8000 on a real Lisa either.
The card manual's slot numbers may not be the ROM's. Left as is.

### Printers (`printer.go`, `imagewriter/`)

izmac's ImageWriter decoder, copied: bytes in, PNG pages out at 144 dots to the inch,
a page when the paper has gone past it or at the end. On a serial port it sits on the
SCC's transmitter, with DCD up and CTS down (LisaEm's lines for its ImageWriter; the
driver takes CTS up as "wait"). On a parallel port, from LisaEm's ADMP: OCD low, BSY
high, a byte taken at every write to port A while the port is enabled, acknowledged by a
pulse on CA1.

The Office System's driver, read off the wire: a line of CAN, then `ESC E ESC T16 ESC f
ESC > SI ESC " ESC Y ESC o`, and per strip `ESC P SI ESC < ESC f ESC Tnn LF ESC Fnnnn
ESC gnnn` and the graphics. `ESC g` is three digits counting eights of bytes, where the
Mac sends `ESC G` and four; the pitch is the proportional elite, 160 dots across, and the
paper moves a 144th between two passes of a strip. Preferences, Connect Devices, says
which port has an Imagewriter; LisaWrite's Format for Printer, New Printer, picks one
when there are several (the card's connectors are "slot N connector 1/2", lower/upper).

### Office System mouse

The Office System moves the pointer 2 lines for every 3 counts of vertical mouse motion,
for the Lisa's tall pixels. The operator scales by 3/2 to land where aimed.

The COPS reports mouse motion every few milliseconds, as the system asks. Motion not
reported yet goes first when the button changes: otherwise a click right after a long
move lands short, where the pointer was when it was pressed.

### The operator and the activities

`operator` drives a Lisa as a person does: the pointer, found first in the top left
corner by pushing it there and then counted from (the system puts it in the middle when
it starts, and `Forget` finds it again), clicks, double clicks, drags, menus, keys by the
names of the layout, typing, and diskettes fed once the drive is empty. The headless
`-script` steps are its `RunScript`.

`activities` has a test for each page of `doc/activities`, run with
`IZLISA_ACTIVITY_SCREENSHOTS=1 go test ./activities`. It downloads the ROM, the Office
System 3.1 and LisaTest from Bitsavers into `build/cache` (checked by SHA-256; the 7z is
read by `github.com/bodgit/sevenzip`), and writes framed pictures and GIFs to
`build/activities/images`. The clock starts at `Configuration.ClockStart`, 1 April 1985,
and the parameter memory is blank, so the runs come out the same. Two ProFiles are kept
in the cache: the Office System installed as the installing page leaves it, and the
same with the six tools installed.

Facts of the Office System found on the way:

- The installer marks diskette 1 and wants the same copy back at the end.
- A tool on its diskette is a master copy that can't be moved: it is duplicated there
  and the duplicate dragged to the Disk. LisaCalc, LisaGraph, LisaDraw, LisaList and
  LisaProject then ask to make the first copy, tied to this Lisa; LisaWrite 3.1 doesn't.
- Double-clicking a stationery pad tears a sheet off, to its left; it is opened by a
  double click of its own.
- The Calculator takes `*` and Enter from the keypad, not Shift-8 and Return.
- LisaProject connects tasks dragged centre to centre, and takes a task's duration on
  Tab. LisaList sorts by the Row Order menu; a typed sort order is "not recognizable".

## Milestones

1. **Skeleton — done.** Configuration, ROM download/merge (checked by SHA-1), MMU, setup
   mode, I/O decode, control latch, video latch, status register, vertical retrace,
   headless frontend with `-png`. Unit tests for the MMU.
   *Result:* the ROM gets through its MMU, memory and CPU tests and draws its test screen,
   then stops at **error 52, I/O board COPS**.
2. **Keyboard COPS — done**, along with the serial number, parity and the SCC, which the
   self-test reached next. *Result:* the CPU and memory boards pass and the I/O board test
   starts. The ROM shows `H/00` and waits for the floppy controller (`DSKTST`, $FE114A):
   VIA2 PB6 high, then the self-test result at index $0B, the ROM version at $18 and the
   drive type at $0A.
3. **Floppy — done.** *Result:* with no disk the self-test passes and the ROM shows the
   boot menu ("STARTUP FROM", the diskette as Command-2). With
   `077-0140_lisa2_sys_dia_3.0.dc42` from bitsavers `bits/Apple/Lisa/diagnostics/`,
   Command-2 boots LisaTest to its menu. Writing is used since by the activities: the
   Office System writes to its diskettes, and LisaGuide to its own.
4. **ProFile — done.** *Result:* the Office System 3.1 installer, booted from diskette 1
   with a blank ProFile attached, finds the drive, initialises it, copies the five
   diskettes and makes it the startup disk. A new run with only the ProFile boots Office
   System 3.1 to its desktop. The install, scripted in the headless frontend, takes about
   34,500 frames (16 seconds of host time). Getting there also needed the floppy
   controller's shared RAM bytes above.
5. **ebiten frontend — done.** `frontend/lisaebiten`: a Lisa frame per ebiten update
   (both 60 Hz), each pixel drawn 2×3, the mouse captured and its movement halved both
   ways (the Office System moves 1 pixel across and 2/3 of a line down per count), keys
   mapped by position from the ROM's AsciiTable, Alpha Lock on caps lock as a locking
   key, diskettes by drag and drop, closing the window pressing the power switch, the
   title showing the speed in MHz. The sound goes through ebiten audio with izmac's
   resampling stream (copied), and F9 draws the keyboard under the screen, its layout in
   `frontend/shared/lisalayout`. Run on a display: LisaTest's short test. Not yet confirmed
   there: the pointer's speed, the sound, typing punctuation, the F9 keyboard, and the
   shutdown on closing (checked headless: the Office System powers off in under 1200
   frames and boots cleanly again).
6. **Timing — done.** The wait states of the shared memory, CRDY off the scan lines, and the
   reset on a double bus fault. Checked: the full install from the five diskettes, then
   "Start Up", which restarts the Lisa and boots it from the ProFile to the desktop;
   LisaTest from its diskette; the beep's 125 ms.
7. **LisaTest — done.** Its short test, which runs the CPU board, memory, I/O board and
   diskette checks, reports "LISATEST HAS VERIFIED THAT THIS SYSTEM IS WORKING PROPERLY"
   (with the ProFile check skipped, none attached). Getting there needed: the serial
   number decoded as LisaTest does, the forced soft and hard errors and the error latch's
   format, the bus timeout, the I/O and E clock wait states, composite sync and the video
   bit, the COPS clock, and the floppy controller's `$88`, `$84` and even byte writes.
8. **Activities — done.** Pages in `doc/activities`, each with a test that makes its
   pictures: installing the Office System, LisaGuide, first steps, LisaWrite, LisaCalc
   with LisaGraph, LisaDraw, LisaProject, LisaList, printing, two ProFiles, the Workshop
   with Pascal, BASIC, Xenix and LisaTest.
9. **Serial ports — done.** The asynchronous receiver with its FIFO, interrupts and baud
   rate, the Lisa's clocks, the decoding at $D200, and the host side; LisaTerminal talks
   to a TCP server both ways.
10. **2-port parallel card — done**, in slots 1 and 2; slot 3 fails the card's status
    check, as the card's own code would on a real Lisa (see Expansion slots).
11. **ImageWriter — done.** izmac's decoder, copied, with the Lisa's `ESC g`; on a
    serial port or a parallel one. LisaWrite prints a page to it on Serial B and on the
    card's upper connector.
12. **The bugs the activities found — done.** A blank parameter memory is $FF, not
    zeros, and the COPS replaces the reset report left unread (see their sections):
    Xenix starts from the ProFile and gets its first key. Xenix's 10 MB answer is for the 2/10's
    Widget, and the card in slot 3 fails on its own (see Expansion slots).
13. **Lisa 2/10 — done.** `-model 2/10`: the floppy controller's ROM `$88` and its I/O
    at `$0800`, the VIAs' fast timers, and the Widget, with its own commands and spare
    table, on the built-in port (see Widget). The Sony is the same drive `$80` as on the
    2/5 (LisaEm and the boot ROM agree), not another one. LisaTest's short test passes.
14. **Macintosh XL — done.** `-model xl`: the 2/10 with the boot ROM 3A, the screen kit's
    608 by 431 square pixels and its video timing, and MacWorks' write protect routine.
    MacWorks XL 3.0 starts from its diskette, installs itself on the Widget with Hard
    Disk Install, and starts the Finder from it (see the activity).
15. **Macintosh software unchanged — done.** MacPaint 1.5's stock 400K `.dsk` (System
    2.0, Finder 4.1) starts under MacWorks XL as its System disk, and MacPaint draws and
    saves back to it. A `.dsk` is bare blocks with no tags, which the image code already
    read and wrote back as such; only a test and the docs were added.
16. **Files sorted by what they are — done.** `files.go`: the files after the options are
    told apart by content (Disk Copy header or size for diskettes, bigger images for hard
    disks, 16Kb with the version word at $3FFC for boot ROMs) and put in place by
    `Configuration.settle`: the model from them when `-model` is not given (a Mac volume,
    MACWORKS XL in capitals, or the ROM 3A make an XL; `-widget` a 2/10), hard disks on the
    model's port and then on 2-port cards, and on a 2/10 or XL `-profile` and
    `-parallel-printer` on a card. Diskettes after the first are queued in the floppy
    controller and go in 2 s after each eject, read from their files then: the Office
    System's installer marks its first diskette and checks the mark when it comes back, so
    a copy made before the start is refused, and the same file named twice is not.

## Next

1. **Release.** Confirm the window on a display (see milestone 5) and tag `v0.1.0`; the
   release workflow makes a draft with the Linux, Windows and macOS builds. Then perhaps
   a Homebrew formula in the tap, and its workflow, as izmac's.
2. **Macintosh XL.** Mac applications to run on it: Bitsavers has none, only MacWorks XL
   and its System Disk. MacWorks Plus, also on Bitsavers, needs the 3A ROM too and an
   800K drive; untried.
3. **The 2/10**: whether its boot beep is really an octave above the 2/5's (see Clocks),
   and an activity for it.
4. **Smaller gaps.**
   - The clock starts with its year counted from 2020, so Apple's software, which counts
     from 1980, shows the host's date 40 years early; the activities set the clock in
     1985.
   - The NMI key, Apple-Shift-Enter into the debugger (`cops.go`).
   - Keyboards other than US: what the ID's top bits mean.
   - Unconfirmed: the mouse report period, and the MMU's limits at the edge of stack
     segments.
5. **More activities.** LisaTerminal on a serial port to a TCP server; two Lisas on
   serial; other software on Bitsavers if its images work.
