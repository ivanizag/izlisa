# izlisa implementation plan

An Apple Lisa emulator in Go, built on [iz68000](https://github.com/ivanizag/iz68000) and
following the structure and conventions of izmac.

## Scope

- **Machine**: Lisa 2/5: boot ROM revision H, 1 MB RAM (512 KB to 2 MB), one 400K Sony
  drive, a ProFile hard disk on the parallel port.
- **Later models**: the Lisa 2/10 (internal Widget) and the Macintosh XL (ROM 3A, the
  screen kit) as rows of a model table, as izmac does. The Lisa 1 and its Twiggy drives
  are out of scope for now.
- **Floppy, keyboard and serial number**: emulated at the level of their protocols, not by running the
  6504 and COPS firmware.
- **Timing**: instruction level, driven by the scan line, as in izmac.
- **Pure Go**, headless frontend first, then ebiten. The 6522 is imported from izmac
  unchanged; a component that needs changes for the Lisa (the 8530) is copied into
  `component/`, and izmac is never modified.

## Sources

The authority is the boot ROM listing when it and the manual disagree: the listing is
what actually runs.

- *Lisa Hardware Manual*, September 1982 draft, bitsavers
  `pdf/apple/lisa/hardware/Lisa_Hardware_Manual_Sep82.pdf`.
- *Lisa Boot ROM Asm Listing*, revision H, bitsavers
  `pdf/apple/lisa/firmware/Lisa_Boot_ROM_Asm_Listing.TEXT`. CR line endings.
- *Lisa Boot ROM Manual* V1.3, February 1984, for revision H.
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

The VIAs' clock is not confirmed yet. The parallel card manual says the board's VIAs run at
500 kHz, so the emulator uses CPU/10 for now.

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
| $D000–$D3FF | SCC, channel B control at $D241 (A ctl +2, data +4) |
| $D01C | Contrast latch |
| $D901 | Parallel port VIA, registers every 8 bytes |
| $DD81 | Keyboard COPS VIA, registers every 2 bytes |
| $E000–$E01E | Control latch, see below |
| $E800 | Video address latch: bits 5–0 select the 32 KB page; bit 7 is the LED |
| $F000 | Memory error address latch |
| $F801 | Status register, active low: bit 0 soft error, 1 parity, 2 vertical retrace, 4 video bit, 5 csync, 6 inverse video |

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

### Floppy controller (high level)

The CPU and the 6504 talk through the shared RAM. Indexes below are byte indexes into the
1 KB (address = $FCC001 + 2×index):

| Index | Contents |
|---|---|
| $00 | Go byte: $81 execute, $83 seek, $85 clear status, $86/$87 enable/disable interrupt, $88 loop in RAM, $89 loop in ROM |
| $01 | Function for $81: 0 read, 1 write, 2 unclamp (eject), 3 format, 4 verify, 9 clamp |
| $02 | Drive ($00 / $80) |
| $03–$05 | Side, sector, track |
| $06 | Speed |
| $07 | Format confirmation ($FF) |
| $08 | Error status |
| $09 | Interleave |
| $0A | Drive type (Twiggy 0, Sony 1, …) |
| $0B | Self-test result |
| $18 | ROM version |
| $2F | Interrupt status |
| $1F4 | Buffer: 12-byte tag, then 512 bytes of data |

The controller's interrupt reaches the CPU through the FDIR line (parallel VIA port B bit
4). The disk images are DC42 with tags.

### Keyboard COPS (high level, `cops.go`)

VIA1 lines: port A carries data both ways; CA1 means "the COPS put a byte on port A";
PB0 out (low holds the keyboard and mouse in reset); PB4 in FDIR; PB6 in CRDY (low = ready
for a command). To send a command: put it in ORA, wait for CRDY low, set DDRA=$FF, wait for
CRDY high, set DDRA=0. When the reset line is released, the COPS sends $80 and the keyboard
ID: $BF is the final US keyboard, and the ROM masks it with $3F. Commands, reset codes,
mouse (`00 dx dy`) and clock (`80 Ey dd dh hm ms st`) are documented in `cops.go`.

### Serial number (`serial.go`)

`RDSERN` reads bit 15 of 112 words at $FE8000 (special I/O, address bit 15 set, setup off).
The video state PROM supplies the bits as the screen scans. That's emulated as a stream
built from a serial number that passes the ROM's checksum, restarted whenever the
vertical retrace interrupt latch is touched. `serial_test.go` decodes the stream the way
the ROM does. LOS also reads the serial number and may do it differently.

### Parity

With DIAG2 set, writes store the wrong parity. Reading such a byte with hard error
detection enabled latches the error: NMI (level 7), status bit 1 low, and the physical
address >> 5 in the memory error latch. Turning detection off clears it. Nothing else
about parity is emulated.

### SCC

A copy of izmac's SCC in `component/`. izmac itself is not changed: a component that needs
Lisa changes is copied here. Its offsets are B ctl +0, A ctl +2, B data +4, A data +6. The
copy adds what the ROM's test needs: local loopback (WR14 bit 4), and WR2 shared by both
channels, with RR2 of channel A returning it unmodified.

### Still to read up on

- The ProFile handshake on VIA2. The boot ROM's ProFile code is the reference.
- VIA2 port B: bit 6 is DSKDIAG, the floppy controller's "alive" line, which the ROM waits for.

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
3. **Floppy**: the go-byte commands, a Sony drive, DC42 images with tags, the FDIR
   interrupt. Goal: boot a floppy (Office System diagnostics or the LOS installer).
4. **ProFile** on VIA2, with block images. Goal: boot Lisa Office System 3.1.
5. **ebiten frontend**: screen with aspect correction, keyboard, mouse.
6. **Later:** the SCC, sound, the parameter memory saved to a file, the serial number,
   ImageWriter, the Widget (2/10), the Mac XL (3A + MacWorks).
