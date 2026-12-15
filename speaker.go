package izlisa

/*
The speaker. The tone is the shift register of the keyboard VIA set to shift
out free running at the rate of its timer 2 (ACR mode 4): the byte goes round
and round on CB2, $0F making a square wave with a period of 16 edges of the
timer. The volume is the bits 1 to 3 of the port B of the same VIA, into a
3 bit DAC. Any other mode of the shift register leaves the speaker silent:
that is how the ROM ends a beep.

A sample is made for each scan line of the Lisa, the average of the speaker
over it, as the VIA moves CB2 more often than that. The Macintosh XL's lines
are shorter, and its samples are as the Lisa's.
*/

// SoundSampleRateHz is the rate of the samples, one a scan line of the Lisa
const SoundSampleRateHz = CPUClockHz / cyclesPerLine

// AudioSink takes the sound of the Lisa as it is made
type AudioSink interface {
	PushSample(sample float32)
}

const (
	viaAcrShiftMode      = 7 << 2
	viaAcrShiftOutT2Free = 4 << 2
	via1PortBVolume      = 7 << 1
	viaRegACR            = 11

	// speakerLevel is the amplitude at the top volume, short of full scale
	speakerLevel = 0.5
)

type speaker struct {
	lisa *Lisa
	sink AudioSink

	sum    float64
	cycles uint64
}

// SetAudioSink sends the sound to a sink, or nowhere if nil
func (l *Lisa) SetAudioSink(sink AudioSink) {
	l.speaker.sink = sink
}

// level is where the speaker is now, from -1 to 1
func (s *speaker) level() float64 {
	via := s.lisa.via1
	if via.Read(viaRegACR)&viaAcrShiftMode != viaAcrShiftOutT2Free {
		return 0
	}
	volume := float64(via.GetPortB()&via1PortBVolume>>1) / 7
	if via.DataLineLow() {
		return -volume
	}
	return volume
}

// add counts the level for some cycles, and hands over a sample each line
func (s *speaker) add(cycles uint64) {
	if s.sink == nil {
		return
	}
	level := s.level()
	for cycles > 0 {
		n := min(cycles, cyclesPerLine-s.cycles)
		s.sum += level * float64(n)
		s.cycles += n
		cycles -= n
		if s.cycles == cyclesPerLine {
			s.sink.PushSample(float32(s.sum / cyclesPerLine * speakerLevel))
			s.sum, s.cycles = 0, 0
		}
	}
}
