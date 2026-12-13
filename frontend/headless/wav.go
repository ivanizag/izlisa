package main

import (
	"encoding/binary"
	"os"

	"github.com/ivanizag/izlisa"
)

// wavRecorder keeps the sound of the Lisa to write it as a WAV file: 16 bit
// mono at the rate the Lisa makes it
type wavRecorder struct {
	samples []int16
}

func (w *wavRecorder) PushSample(sample float32) {
	w.samples = append(w.samples, int16(max(-1, min(1, sample))*32767))
}

func (w *wavRecorder) write(filename string) error {
	rate := uint32(izlisa.SoundSampleRateHz)
	data := uint32(len(w.samples) * 2)
	header := struct {
		Riff          [4]byte
		Size          uint32
		Wave, Fmt     [4]byte
		FmtSize       uint32
		Format, Chans uint16
		Rate, Bytes   uint32
		Align, Bits   uint16
		Data          [4]byte
		DataSize      uint32
	}{
		[4]byte{'R', 'I', 'F', 'F'}, 36 + data,
		[4]byte{'W', 'A', 'V', 'E'}, [4]byte{'f', 'm', 't', ' '},
		16, 1, 1, rate, rate * 2, 2, 16,
		[4]byte{'d', 'a', 't', 'a'}, data,
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := binary.Write(f, binary.LittleEndian, header); err != nil {
		return err
	}
	return binary.Write(f, binary.LittleEndian, w.samples)
}
