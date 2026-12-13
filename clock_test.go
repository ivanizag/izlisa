package izlisa

import (
	"bytes"
	"testing"
	"time"
)

// setClock sends set mode, the nibbles and then the modes, as LisaTest does
func setClock(k *copsClock, cycles uint64, nibbles []uint8, modes uint8) {
	k.modes(0x2c, cycles)
	for _, n := range nibbles {
		k.nibble(0x10 | n)
	}
	k.modes(modes, cycles)
}

func TestClockReadsTheHostTime(t *testing.T) {
	k := newCopsClock(time.Date(2026, time.December, 13, 19, 8, 15, 300_000_000, time.UTC))
	// 2026 is year 14 from 1980, the 13th of December is the day 347
	want := []uint8{0x80, 0xee, 0x34, 0x71, 0x90, 0x81, 0x53}
	if got := k.read(0); !bytes.Equal(got, want) {
		t.Errorf("read % x, want % x", got, want)
	}
}

func TestClockStoppedAndSetToZero(t *testing.T) {
	k := newCopsClock(time.Now())
	setClock(&k, 100, make([]uint8, clockNibbles), 0x24)
	want := []uint8{0x80, 0xe0, 0, 0, 0, 0, 0}
	if got := k.read(100 + 10*CPUClockHz); !bytes.Equal(got, want) {
		t.Errorf("read % x, want % x: a stopped clock moved", got, want)
	}
}

func TestClockRunsWithTheCycles(t *testing.T) {
	k := newCopsClock(time.Now())
	// Year 3, day 59, 23:59:59.5
	setClock(&k, 0, []uint8{0, 0, 0, 0, 0, 3, 0, 5, 9, 2, 3, 5, 9, 5, 9, 5}, 0x25)
	want := []uint8{0x80, 0xe3, 0x06, 0x00, 0x00, 0x00, 0x00}
	if got := k.read(CPUClockHz / 2); !bytes.Equal(got, want) {
		t.Errorf("read % x, want % x after half a second", got, want)
	}
}

func TestClockGoesIntoTheNextYear(t *testing.T) {
	k := newCopsClock(time.Now())
	// 1981 has 365 days: year 1, day 365, 23:59:59.9
	setClock(&k, 0, []uint8{0, 0, 0, 0, 0, 1, 3, 6, 5, 2, 3, 5, 9, 5, 9, 9}, 0x25)
	want := []uint8{0x80, 0xe2, 0x00, 0x10, 0x00, 0x00, 0x00}
	if got := k.read(CPUClockHz / 10); !bytes.Equal(got, want) {
		t.Errorf("read % x, want % x", got, want)
	}
}

func TestClockSetsOnlyTheNibblesSent(t *testing.T) {
	k := newCopsClock(time.Date(2026, time.December, 13, 19, 8, 15, 300_000_000, time.UTC))
	// Only the timer, with the clock running
	setClock(&k, 0, []uint8{0, 0, 0, 0, 2}, 0x25)
	want := []uint8{0x80, 0xee, 0x34, 0x71, 0x90, 0x81, 0x53}
	if got := k.read(0); !bytes.Equal(got, want) {
		t.Errorf("read % x, want % x", got, want)
	}
	if k.timerSeconds != 2 {
		t.Errorf("timer %v, want 2", k.timerSeconds)
	}
}

func TestClockTimerInterrupts(t *testing.T) {
	k := newCopsClock(time.Now())
	setClock(&k, 0, []uint8{0, 0, 0, 0, 2}, 0x26)
	if k.timerRanOut(2*CPUClockHz - 1) {
		t.Error("ran out early")
	}
	if !k.timerRanOut(2 * CPUClockHz) {
		t.Error("didn't run out after 2 seconds")
	}
	if k.timerRanOut(3 * CPUClockHz) {
		t.Error("ran out twice")
	}
}

func TestClockGoesPastADayTheYearHasNot(t *testing.T) {
	k := newCopsClock(time.Now())
	// 1995 has 365 days: year 15, day 366, 23:59:59.9
	setClock(&k, 0, []uint8{0, 0, 0, 0, 0, 0xf, 3, 6, 6, 2, 3, 5, 9, 5, 9, 9}, 0x25)
	want := []uint8{0x80, 0xe0, 0x00, 0x10, 0x00, 0x00, 0x00}
	if got := k.read(CPUClockHz / 10); !bytes.Equal(got, want) {
		t.Errorf("read % x, want % x", got, want)
	}
}

func TestClockRunsForYears(t *testing.T) {
	k := newCopsClock(time.Now())
	// Year 0, day 1, midnight, and 4 years of 1461 days later
	setClock(&k, 0, []uint8{0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0}, 0x25)
	want := []uint8{0x80, 0xe4, 0x00, 0x10, 0x00, 0x00, 0x00}
	if got := k.read(1461 * 86400 * CPUClockHz); !bytes.Equal(got, want) {
		t.Errorf("read % x, want % x", got, want)
	}
}
