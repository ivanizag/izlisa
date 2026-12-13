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
