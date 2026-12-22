package izlisa

import "testing"

/*
decodeLikeTheRom is RDSERN from the boot ROM after the reads: FindSync and
GetNibbles on each block of 56 bits, as a circle, and CheckSum.
*/
func decodeLikeTheRom(t *testing.T, s *serialNumber) ([]uint8, bool) {
	t.Helper()
	var bits [2 * serialBlockBits]bool
	for i := range bits {
		bits[i] = s.nextBit()
	}

	save := []uint8{}
	for block := 0; block < 2; block++ {
		circle := bits[block*serialBlockBits : (block+1)*serialBlockBits]
		at := 0
		next := func() uint8 {
			b := circle[at%serialBlockBits]
			at++
			if b {
				return 1
			}
			return 0
		}

		// FindSync, two passes at most
		d0 := uint8(0)
		found := false
		for i := 0; i < 2*serialBlockBits; i++ {
			d0 = d0<<1 | next()
			if d0 == 0xff {
				found = true
				break
			}
		}
		if !found {
			return nil, false
		}
		save = append(save, d0>>4, d0&0xf)

		// GetNibbles, BytesPerRead-1 bytes
		for i := 0; i < 6; i++ {
			b := uint8(0)
			for j := 0; j < 8; j++ {
				b = b<<1 | next()
			}
			save = append(save, b>>4, b&0xf)
		}
	}

	expected := int(save[24])*100 + int(save[25])*10 + int(save[26])
	sum := 0
	for _, n := range save[:24] {
		sum += int(n)
	}
	sum += int(save[27]) - 4*0xf
	return save, sum == expected
}

func TestSerialNumberPassesTheRomCheck(t *testing.T) {
	s := defaultSerialNumber()
	save, ok := decodeLikeTheRom(t, s)
	if !ok {
		t.Fatalf("the ROM would reject %x", save)
	}
}

func TestSerialNumberRestarts(t *testing.T) {
	s := defaultSerialNumber()
	s.nextBit()
	s.restart()
	if _, ok := decodeLikeTheRom(t, s); !ok {
		t.Fatal("not decoded after a restart")
	}
}

/*
decodeLikeLisaTest is the check of LisaTest 3.0's CPU board test. It reads
the blocks the same way, but finds the sync differently: on each block, as a
circle, it skips the bits set it starts on, then looks for eight set in a
row. A bit set right before a sync makes that a run of nine, found one bit
early. Then it takes twelve nibbles after the sync of each block, and the
nibbles 20 to 22, as decimal digits, are the sum of the nibbles 0 to 19 and
23.
*/
func decodeLikeLisaTest(t *testing.T, s *serialNumber) ([]uint8, bool) {
	t.Helper()
	var bits [2 * serialBlockBits]bool
	for i := range bits {
		bits[i] = s.nextBit()
	}

	nibbles := []uint8{}
	for block := 0; block < 2; block++ {
		circle := bits[block*serialBlockBits : (block+1)*serialBlockBits]
		at := 0
		next := func() uint8 {
			b := circle[at%serialBlockBits]
			at++
			if b {
				return 1
			}
			return 0
		}

		for next() == 1 {
		}
		d0 := uint8(0)
		for d0 != 0xff {
			if at > 2*serialBlockBits {
				return nil, false
			}
			d0 = d0<<1 | next()
		}
		for i := 0; i < 12; i++ {
			n := uint8(0)
			for j := 0; j < 4; j++ {
				n = n<<1 | next()
			}
			nibbles = append(nibbles, n)
		}
	}

	expected := int(nibbles[20])*100 + int(nibbles[21])*10 + int(nibbles[22])
	sum := int(nibbles[23])
	for _, n := range nibbles[:20] {
		sum += int(n)
	}
	return nibbles, sum == expected
}

func TestSerialNumberPassesTheLisaTestCheck(t *testing.T) {
	if nibbles, ok := decodeLikeLisaTest(t, defaultSerialNumber()); !ok {
		t.Fatalf("LisaTest would reject %x", nibbles)
	}
}

// The Lisa OS takes 12345678, the digits that start the second block, as
// $007BB26E: the disks formatted in izlisa carry it
func TestOSSerialNumber(t *testing.T) {
	if got := OSSerialNumber(); got != 0x007bb26e {
		t.Errorf("$%08X", got)
	}
}

// A serial number of -serial reads as its digits to the ROM, LisaTest and
// the Lisa OS, which takes the twelve nibbles after each sync as LisaTest
func TestSerialOption(t *testing.T) {
	for _, text := range []string{"00100168", "$000100A8", "0x000100a8"} {
		digits, err := parseSerial(text)
		if err != nil {
			t.Fatal(err)
		}
		if got := osSerialOf(digits); got != 0x000100a8 {
			t.Errorf("%v is $%08X", text, got)
		}
		s := serialNumberWith(digits)
		if save, ok := decodeLikeTheRom(t, s); !ok {
			t.Errorf("the ROM would reject %x", save)
		}
		nibbles, ok := decodeLikeLisaTest(t, s)
		if !ok {
			t.Errorf("LisaTest would reject %x", nibbles)
		}
		for i, d := range digits {
			if nibbles[12+i] != d {
				t.Errorf("%v: nibble %v is %v, not %v", text, 12+i, nibbles[12+i], d)
			}
		}
	}
	for _, bad := range []string{"1234567", "1234567a", "90000000", "$03E80000", "$xyz"} {
		if _, err := parseSerial(bad); err == nil {
			t.Errorf("%q taken", bad)
		}
	}
}
