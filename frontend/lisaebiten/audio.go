package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"

	"github.com/ivanizag/izlisa"
	izaudio "github.com/ivanizag/izlisa/audio"
)

/*
The sound of the Lisa handed to the ebiten player. The Lisa makes a sample
each scan line and the player wants its own rate, so the audio stream sits
between the two: it resamples, and takes samples from the emulation as the
player's goroutine reads them.
*/
type ebitenAudio struct {
	stream  *izaudio.Stream
	player  *audio.Player
	samples []float32
}

const (
	audioSampleRate = 48000

	// A quarter of a second rides out a pause of the emulation without
	// the sound lagging the screen much
	audioQueueSamples = izlisa.SoundSampleRateHz / 4

	// bytesPerSample is two channels of a float32 each
	bytesPerSample = 8
)

func newEbitenAudio(l *izlisa.Lisa) (*ebitenAudio, error) {
	s := &ebitenAudio{
		stream: izaudio.NewStream(
			izlisa.SoundSampleRateHz, audioSampleRate, audioQueueSamples),
	}
	player, err := audio.NewContext(audioSampleRate).NewPlayerF32(s)
	if err != nil {
		return nil, err
	}
	s.player = player
	l.SetAudioSink(s)
	return s, nil
}

// PushSample takes a sample from the Lisa
func (s *ebitenAudio) PushSample(sample float32) {
	s.stream.Push(sample)
}

// Read fills the player's buffer with pairs of little endian float32, the
// same sample for both channels
func (s *ebitenAudio) Read(buffer []byte) (int, error) {
	wanted := len(buffer) / bytesPerSample
	if wanted == 0 {
		return 0, nil
	}
	if cap(s.samples) < wanted {
		s.samples = make([]float32, wanted)
	}
	s.samples = s.samples[:wanted]
	s.stream.Read(s.samples)
	for i, sample := range s.samples {
		bits := math.Float32bits(sample)
		for channel := range 2 {
			at := (i*2 + channel) * 4
			buffer[at] = byte(bits)
			buffer[at+1] = byte(bits >> 8)
			buffer[at+2] = byte(bits >> 16)
			buffer[at+3] = byte(bits >> 24)
		}
	}
	return wanted * bytesPerSample, nil
}

func (s *ebitenAudio) start() {
	s.player.Play()
}
