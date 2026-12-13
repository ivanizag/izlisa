package izlisa

import (
	"math"
	"testing"
)

type sampleRecorder []float32

func (r *sampleRecorder) PushSample(sample float32) {
	*r = append(*r, sample)
}

func via1Write(l *Lisa, reg uint8, value uint8) {
	l.mm.accessIO(ioVia1Base+uint32(reg)<<1, true, value)
}

// tone sets up the keyboard VIA as the ROM's TONE does
func tone(l *Lisa, frequency uint8, volume uint8) {
	via1Write(l, 2, 0x0e)      // DDRB: the volume bits out
	via1Write(l, 0, volume<<1) // ORB: the volume
	via1Write(l, 11, 0x10)     // ACR: shift out free running under T2
	via1Write(l, 8, frequency) // T2 low latch: the rate
	via1Write(l, 10, 0x0f)     // SR: a square wave
}

func runLines(l *Lisa, lines int) {
	target := l.cycles + uint64(lines*cyclesPerLine)
	for l.cycles < target {
		l.step()
	}
}

// idleLisa runs a ROM that waits in a loop, for the tests where only the time
// passing matters
func idleLisa(t *testing.T) *Lisa {
	t.Helper()
	rom := make([]uint8, romSize)
	copy(rom, []uint8{
		0x00, 0x00, 0x08, 0x00, // the stack at $800
		0x00, 0xfe, 0x00, 0x08, // the program at $FE0008
		0x60, 0xfe, // BRA.S *
	})
	return newLisa(NewConfiguration(), rom)
}

func TestSpeakerPlaysTheTone(t *testing.T) {
	l := idleLisa(t)
	var samples sampleRecorder
	l.SetAudioSink(&samples)

	tone(l, 0x20, 7)
	runLines(l, 2000)

	// The period is 16 edges of T2L+2 VIA cycles, each 10 processor cycles
	period := 16 * (0x20 + 2) * viaCycleDivider
	want := float64(CPUClockHz) / float64(period)

	crossings := 0
	peak := float32(0)
	for i := 1; i < len(samples); i++ {
		if (samples[i-1] < 0) != (samples[i] < 0) {
			crossings++
		}
		peak = max(peak, samples[i])
	}
	got := float64(crossings) / 2 / (float64(len(samples)) / SoundSampleRateHz)
	if math.Abs(got-want)/want > 0.05 {
		t.Errorf("the tone is %.0f Hz, want %.0f Hz", got, want)
	}
	if math.Abs(float64(peak)-speakerLevel) > 0.01 {
		t.Errorf("the peak is %v at the top volume, want %v", peak, speakerLevel)
	}

	// Clearing the shift mode is how the ROM ends a beep
	via1Write(l, 11, 0x00)
	samples = samples[:0]
	runLines(l, 100)
	for i, s := range samples[2:] {
		if s != 0 {
			t.Fatalf("sample %v is %v after the tone ended", i, s)
		}
	}
}

// The VIAs answer in step with the E clock, every 10 cycles, and the memory
// goes on at the next machine cycle: an instruction that reads one ends on
// both
func TestViaAccessesWaitForTheEClock(t *testing.T) {
	rom := make([]uint8, romSize)
	copy(rom, []uint8{
		0x00, 0x00, 0x08, 0x00, // the stack at $800
		0x00, 0xfe, 0x00, 0x08, // the program at $FE0008
		0x10, 0x39, 0x00, 0xfc, 0xdd, 0x81, // MOVE.B $FCDD81,D0
		0x4e, 0x71, // NOP
		0x60, 0xf6, // BRA.S to the MOVE
	})
	l := newLisa(NewConfiguration(), rom)
	l.mm.mmu.limit[0][126] = 0x900 // the I/O space, the ROM is there in setup mode
	for range 50 {
		l.step() // the MOVE
		if l.cycles%(viaCycleDivider*machineCycle/2) != 0 {
			t.Fatalf("the access ended at cycle %v", l.cycles)
		}
		l.step()
		l.step()
	}
}
