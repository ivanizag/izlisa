package component

import "testing"

// asyncChannel is a chip with its channel A receiving at 9600 baud, 8 bits
// and one stop bit, off a 3.6864MHz clock divided by 16
func asyncChannel(t *testing.T, rxInterrupt uint8) *SCC8530 {
	t.Helper()
	s := NewSCC8530(cyclesPerSecondForTest)
	s.SetClocks(ChannelA, 4_000_000, 3_686_400)
	write := func(register uint8, value uint8) {
		if register >= 8 {
			s.Write(ChannelA, control, wr0PointHigh|(register-8))
		} else {
			s.Write(ChannelA, control, register)
		}
		s.Write(ChannelA, control, value)
	}
	write(4, 1<<6|1<<2) // x16, one stop bit
	write(5, 3<<5)      // 8 bits
	write(12, 10)       // 3686400 / (2 * 12 * 16) = 9600
	write(13, 0)
	write(14, 0) // the generator off RTxC
	write(1, rxInterrupt)
	write(3, 3<<6|wr3RxEnable)
	return s
}

// asyncByteCycles is a byte of ten bits at 9600 baud
const asyncByteCycles = cyclesPerSecondForTest * 10 / 9600

func TestReceivedBytesTakeTheirTime(t *testing.T) {
	s := asyncChannel(t, 0)
	s.Receive(ChannelA, []uint8{'a', 'b'})

	s.Tick(asyncByteCycles - 10)
	if s.Read(ChannelA, control)&rr0RxCharAvailable != 0 {
		t.Fatal("a byte came in before its time")
	}
	s.Tick(20)
	if s.Read(ChannelA, control)&rr0RxCharAvailable == 0 {
		t.Fatal("no byte after its time")
	}
	if got := s.Read(ChannelA, data); got != 'a' {
		t.Errorf("read %q, want 'a'", got)
	}
	if s.Read(ChannelA, control)&rr0RxCharAvailable != 0 {
		t.Error("the second byte came in with the first")
	}
	s.Tick(asyncByteCycles)
	if got := s.Read(ChannelA, data); got != 'b' {
		t.Errorf("read %q, want 'b'", got)
	}
}

func TestAFullFifoLosesBytes(t *testing.T) {
	s := asyncChannel(t, 0)
	s.Receive(ChannelA, []uint8{'1', '2', '3', '4'})
	s.Tick(asyncByteCycles * 5)

	s.Write(ChannelA, control, 1)
	if s.Read(ChannelA, control)&rr1AsyncOverrun == 0 {
		t.Error("no overrun after four bytes into a FIFO of three")
	}
	got := ""
	for s.Read(ChannelA, control)&rr0RxCharAvailable != 0 {
		got += string(rune(s.Read(ChannelA, data)))
	}
	if got != "123" {
		t.Errorf("read %q, want \"123\"", got)
	}
	s.Write(ChannelA, control, wr0ErrorReset)
	s.Write(ChannelA, control, 1)
	if s.Read(ChannelA, control)&rr1AsyncOverrun != 0 {
		t.Error("the overrun survived an error reset")
	}
}

func TestTheReceiverInterruptsOnEveryCharacter(t *testing.T) {
	s := asyncChannel(t, wr1RxInterruptAllChars)
	if s.InterruptAsserted() {
		t.Fatal("an interrupt with nothing received")
	}
	s.Receive(ChannelA, []uint8{'x'})
	s.Tick(asyncByteCycles + 1)
	if !s.InterruptAsserted() {
		t.Fatal("no interrupt for a byte received")
	}
	if got := s.vector(); got != vectorARxAvailable {
		t.Errorf("the vector is $%x, want $%x", got, vectorARxAvailable)
	}
	s.Write(ChannelA, control, 3)
	if s.Read(ChannelA, control)&rr3ARx == 0 {
		t.Error("RR3 does not show the receiver of channel A")
	}
	s.Read(ChannelA, data)
	if s.InterruptAsserted() {
		t.Error("the interrupt stayed once the byte was read")
	}
}

func TestTheFirstCharacterInterruptsOnce(t *testing.T) {
	s := asyncChannel(t, wr1RxInterruptFirstChar)
	s.Receive(ChannelA, []uint8{'a'})
	s.Tick(asyncByteCycles + 1)
	if !s.InterruptAsserted() {
		t.Fatal("no interrupt for the first character")
	}
	s.Read(ChannelA, data)
	s.Receive(ChannelA, []uint8{'b'})
	s.Tick(asyncByteCycles + 1)
	if s.InterruptAsserted() {
		t.Fatal("an interrupt for the second character")
	}
	s.Read(ChannelA, data)
	s.Write(ChannelA, control, wr0EnableIntOnNextRx)
	s.Receive(ChannelA, []uint8{'c'})
	s.Tick(asyncByteCycles + 1)
	if !s.InterruptAsserted() {
		t.Error("no interrupt after it was rearmed")
	}
}

func TestTheGeneratorCountsTheClockItIsGiven(t *testing.T) {
	s := asyncChannel(t, 0)
	c := &s.channels[ChannelA]
	if got := c.brgClockHz(); got != 3_686_400 {
		t.Errorf("off RTxC the clock is %v, want 3686400", got)
	}
	s.Write(ChannelA, control, wr0PointHigh|6)
	s.Write(ChannelA, control, wr14BrgFromPclk)
	if got := c.brgClockHz(); got != 4_000_000 {
		t.Errorf("off PCLK the clock is %v, want 4000000", got)
	}
}

func TestClearToSendIsInRR0(t *testing.T) {
	s := asyncChannel(t, 0)
	if s.Read(ChannelA, control)&rr0Cts != 0 {
		t.Error("CTS is up before it was raised")
	}
	s.SetCts(ChannelA, true)
	if s.Read(ChannelA, control)&rr0Cts == 0 {
		t.Error("CTS is not up after it was raised")
	}
}
