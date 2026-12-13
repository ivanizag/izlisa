package izlisa

/*
The memory management unit of the Lisa. See the Lisa Hardware Manual of
September 1982, section 2.3, and the boot ROM listing, which is the authority
when the two disagree.

The 16Mb logical space is cut in 128 segments of 128Kb, selected by the
address bits 23 to 17. Each segment has two 12 bit registers:

  - the segment origin, SOR: where the segment starts in the physical space,
    in 512 byte pages. The physical space is 2Mb, 4096 pages.
  - the segment limit, SLR: the access control on the bits 11 to 8 and the
    length in pages, in two's complement, on the bits 7 to 0.

There are four sets of them, the contexts. The supervisor always uses the
context 0; the user mode uses the one selected by the SEG1 and SEG2 bits.

The access control codes:

	0100  main memory, read only stack
	0101  main memory, read only
	0110  main memory, read/write stack
	0111  main memory, read/write
	1001  I/O space
	1100  page invalid, the segment is not present
	1111  special I/O space: the boot ROM, and the MMU registers in setup mode
	      anything else is undefined, treated as invalid

The length of a normal segment counts up from its start: $00 is the whole
128Kb, $FF a single page. A stack segment is used from its top down: $FF is
the whole of it and $00 its last page only.
*/

const (
	mmuContexts = 4
	mmuSegments = 128

	segmentShift = 17
	pageShift    = 9
	pageMask     = 0x1ff
	segmentMask  = 0x1_ffff

	physicalMask = 0x1f_ffff // 2Mb

	accessStackReadOnly  = 0x4
	accessReadOnly       = 0x5
	accessStackReadWrite = 0x6
	accessReadWrite      = 0x7
	accessIO             = 0x9
	accessInvalid        = 0xc
	accessSpecialIO      = 0xf
)

// target is what a logical address resolves to
type target int

const (
	targetFault   target = iota // bus error
	targetRAM                   // the physical space
	targetIO                    // the I/O space, by its offset
	targetSpecial               // the special I/O space: ROM, or MMU registers
)

type mmu struct {
	origin [mmuContexts][mmuSegments]uint16
	limit  [mmuContexts][mmuSegments]uint16
}

func segmentOf(address uint32) int {
	return int(address>>segmentShift) & (mmuSegments - 1)
}

/*
translate maps a logical address through the registers of a context. For
memory segments the result is the physical address; for the I/O space and the
special I/O space it is the offset inside the segment, which the devices are
decoded from.
*/
func (u *mmu) translate(context int, address uint32, write bool) (target, uint32) {
	segment := segmentOf(address)
	slr := u.limit[context][segment]
	offset := address & segmentMask

	switch access := (slr >> 8) & 0xf; access {
	case accessStackReadOnly, accessReadOnly, accessStackReadWrite, accessReadWrite:
		if write && (access == accessStackReadOnly || access == accessReadOnly) {
			return targetFault, 0
		}
		stack := access == accessStackReadOnly || access == accessStackReadWrite
		if !withinLimit(offset>>pageShift, uint32(slr&0xff), stack) {
			return targetFault, 0
		}
		origin := uint32(u.origin[context][segment]&0xfff) << pageShift
		return targetRAM, (origin + offset) & physicalMask

	case accessIO:
		return targetIO, offset

	case accessSpecialIO:
		return targetSpecial, offset

	default:
		return targetFault, 0
	}
}

/*
withinLimit checks the page against the length. The hardware adds the page
number and the length, and the carry out of the bit 7 tells: a normal segment
of length L covers the pages 0 to $FF-L, a stack segment the pages $FF-L to
$FF.

TODO: verify the edge pages on real software, the manual is a draft.
*/
func withinLimit(page uint32, length uint32, stack bool) bool {
	sum := page + length
	if stack {
		return sum >= 0xff
	}
	return sum <= 0xff
}

// readRegister and writeRegister access a register in setup mode. The bit
// 3 of the address selects the origin, set, or the limit, clear: that is
// how the boot ROM uses them, the manual's figure has them the other way.
func (u *mmu) readRegister(context int, address uint32) uint16 {
	segment := segmentOf(address)
	if address&0x8 != 0 {
		return u.origin[context][segment]
	}
	return u.limit[context][segment]
}

func (u *mmu) writeRegister(context int, address uint32, value uint16) {
	segment := segmentOf(address)
	if address&0x8 != 0 {
		u.origin[context][segment] = value & 0xfff
	} else {
		u.limit[context][segment] = value & 0xfff
	}
}
