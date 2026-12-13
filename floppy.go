package izlisa

/*
The floppy controller of the Lisa 2 is a 6504 with its own 4Kb ROM, driving
the 400K Sony drive, and 1Kb of RAM it shares with the main processor on the
odd bytes of $FCC001-$FCC7FF. The 6504 is not run: the controller is emulated
at the level of the commands the boot ROM and the system write to that RAM.

The command block, by offset in the shared RAM, as the boot ROM uses it:

	$00  the command: $81 read/write/format, $83 seek, $85 clear status,
	     $86 enable interrupts, $87 disable interrupts, $88 loop in RAM,
	     $89 loop in ROM, the controller's acknowledgement
	$01  the function for $81: 0 read, 1 write, 2 unclamp (eject),
	     3 format, 4 verify, 9 clamp
	$02  drive, $00 or $80
	$03  side
	$04  sector
	$05  track
	$06  speed
	$07  format confirmation, $FF
	$08  error status
	$09  interleave
	$0A  drive type
	$0B  self test result
	$18  ROM version
	$1F4 the buffer: a 12 byte tag and the 512 bytes of the sector

The shared RAM is battery backed and keeps the parameter memory of the
system at $FCC181-$FCC1FF.

TODO: the commands, the drive and the interrupt. For now it is plain RAM.
*/

const floppySharedSize = 1024

type floppyController struct {
	shared [floppySharedSize]uint8
}

// access is an access to the I/O space of the controller. Only the odd
// bytes are wired.
func (f *floppyController) access(offset uint32, write bool, value uint8) uint8 {
	if offset&1 == 0 {
		return unmappedValue
	}
	index := (offset >> 1) & (floppySharedSize - 1)
	if write {
		f.shared[index] = value
		return 0
	}
	return f.shared[index]
}
