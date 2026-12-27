package main

import (
	"github.com/ebitengine/oto/v3"

	"github.com/ivanizag/izlisa/frontend/shared/bridge"
)

// speaker plays the sound of a Lisa. There is one context for the program,
// with a player for each.
type speaker struct {
	player *oto.Player
}

var soundContext *oto.Context

// openSound gets the sound of the computer ready. Without it all goes on in
// silence.
func openSound() error {
	context, ready, err := oto.NewContext(&oto.NewContextOptions{
		SampleRate:   bridge.SampleRate,
		ChannelCount: 1,
		Format:       oto.FormatFloat32LE,
	})
	if err != nil {
		return err
	}
	<-ready
	soundContext = context
	return nil
}

// soundBuffer is a twentieth of a second, in bytes
const soundBuffer = bridge.SampleRate / 20 * 4

func newSpeaker(m *bridge.Machine) *speaker {
	if soundContext == nil {
		return nil
	}
	player := soundContext.NewPlayer(soundReader{m})
	player.SetBufferSize(soundBuffer)
	player.Play()
	return &speaker{player}
}

func (s *speaker) pause(paused bool) {
	if s == nil {
		return
	}
	if paused {
		s.player.Pause()
	} else {
		s.player.Play()
	}
}

func (s *speaker) close() {
	if s != nil {
		s.player.Pause()
		s.player.Close()
	}
}

type soundReader struct{ m *bridge.Machine }

func (r soundReader) Read(buffer []byte) (int, error) {
	whole := len(buffer) &^ 3
	r.m.ReadSound(buffer[:whole])
	return whole, nil
}
