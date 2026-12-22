package izlisa

import (
	"fmt"
	"strconv"
	"strings"
)

/*
The serial number of the Lisa is in the video state machine PROM, and the
processor reads it one bit at a time as the video scans: the bit 15 of a word
read at $FE8000, the special I/O space with the bit 15 of the address set,
outside the setup mode. The boot ROM routine RDSERN syncs to the vertical
retrace and reads two blocks of 56 words, evenly spaced in time.

Each block is a circle of 56 bits: a sync byte, eight bits set, and six bytes
after it. The ROM finds the sync and keeps it and the six bytes after it as
fourteen nibbles, so the 28 nibbles of both blocks are: the sync, twelve of
the first block, the sync, twelve of the second. They are checked: the
nibbles 24, 25 and 26, as three decimal digits, are the sum of the nibbles 0
to 23 and 27, less the 60 of the two syncs.

The PROM and the timing are not emulated: the reads walk through a stream
built from a serial number, restarted whenever the vertical retrace interrupt
is touched, which RDSERN does right before reading.

The Lisa OS reads it with its own SERNUM, see OSSerialNumber.
*/

const (
	serialBlockBits = 56
	serialSync      = 0xff
)

type serialNumber struct {
	stream [2 * serialBlockBits]bool
	read   int
}

/*
newSerialNumber builds the stream from the 12 nibbles of the first block, and
the first 8 and the last of the second. The three check digits between them
are worked out here.
*/
func newSerialNumber(first [12]uint8, second [8]uint8, last uint8) *serialNumber {
	sum := int(last)
	for _, n := range first {
		sum += int(n)
	}
	for _, n := range second {
		sum += int(n)
	}

	block2 := make([]uint8, 0, 12)
	block2 = append(block2, second[:]...)
	block2 = append(block2, uint8(sum/100%10), uint8(sum/10%10), uint8(sum%10), last)

	s := &serialNumber{}
	s.fillBlock(0, first[:])
	s.fillBlock(serialBlockBits, block2)
	return s
}

func (s *serialNumber) fillBlock(at int, nibbles []uint8) {
	bytes := []uint8{serialSync}
	for i := 0; i < len(nibbles); i += 2 {
		bytes = append(bytes, nibbles[i]<<4|nibbles[i+1])
	}
	for i, b := range bytes {
		for bit := 0; bit < 8; bit++ {
			s.stream[at+i*8+bit] = b&(0x80>>bit) != 0
		}
	}
}

// restart is the vertical retrace interrupt being enabled or disabled
func (s *serialNumber) restart() {
	s.read = 0
}

// nextBit is a read of the high byte of the word
func (s *serialNumber) nextBit() bool {
	bit := s.stream[s.read%len(s.stream)]
	s.read++
	return bit
}

// defaultSerialNumber is an arbitrary serial number with no run of eight
// bits set outside the syncs, and none next to them: each block starts and
// ends with a bit clear. LisaTest finds the sync after skipping the bits set
// it starts on, reading the block as a circle, so a bit set at the end of a
// block would join the sync and move it.
func defaultSerialNumber() *serialNumber {
	return serialNumberWith(defaultSerialDigits)
}

// serialNumberWith is the serial number with the eight digits the Lisa OS
// takes at the start of its second block
func serialNumberWith(digits [8]uint8) *serialNumber {
	return newSerialNumber(
		[12]uint8{0x0, 0x2, 0x1, 0x0, 0x8, 0x3, 0x0, 0x4, 0x1, 0x9, 0x8, 0x4},
		digits, 0x8)
}

// defaultSerialDigits are the eight digits of the serial number the Lisa OS
// takes, the start of the second block
var defaultSerialDigits = [8]uint8{0x1, 0x2, 0x3, 0x4, 0x5, 0x6, 0x7, 0x8}

/*
OSSerialNumber is the serial number of the emulated Lisa as the Lisa OS has
it by default, and keeps it on its disks: its SERNUM reads the eight digits
that start the second block, and makes the first three the high word and
the last five the low word, 12345678 as $007BB26E.
*/
func OSSerialNumber() uint32 {
	return osSerialOf(defaultSerialDigits)
}

func osSerialOf(digits [8]uint8) uint32 {
	high, low := uint32(0), uint32(0)
	for _, d := range digits[:3] {
		high = high*10 + uint32(d)
	}
	for _, d := range digits[3:] {
		low = low*10 + uint32(d)
	}
	return high<<16 | low
}

/*
parseSerial is the serial number of -serial: its eight digits, 00100168, or
the number the Lisa OS keeps, $000100A8 or 0x000100a8, as praminfo shows
them. The first digit is 0 to 7: right after the sync, an 8 or a 9 would
start with a bit set and join it, and the ROM, LisaTest and the OS would find
the sync one bit early.
*/
func parseSerial(text string) ([8]uint8, error) {
	var digits [8]uint8
	hex := ""
	switch {
	case strings.HasPrefix(text, "$"):
		hex = text[1:]
	case strings.HasPrefix(text, "0x"), strings.HasPrefix(text, "0X"):
		hex = text[2:]
	}
	if hex != "" {
		id, err := strconv.ParseUint(hex, 16, 32)
		if err != nil {
			return digits, fmt.Errorf("the serial number %q is not a number in hex", text)
		}
		high, low := id>>16, id&0xffff
		if high > 999 {
			return digits, fmt.Errorf("the serial number %v: its high word, %v, is more than 3 digits", text, high)
		}
		text = fmt.Sprintf("%03d%05d", high, low)
	}
	if len(text) != 8 {
		return digits, fmt.Errorf("the serial number is 8 digits, as 12345678, or in hex as $007BB26E, not %q", text)
	}
	for i, c := range text {
		if c < '0' || c > '9' {
			return digits, fmt.Errorf("the serial number is 8 digits, not %q", text)
		}
		digits[i] = uint8(c - '0')
	}
	if digits[0] > 7 {
		return digits, fmt.Errorf("the serial number %v: izlisa takes a first digit of 0 to 7", text)
	}
	return digits, nil
}
