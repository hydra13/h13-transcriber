package audio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/wav"
)

const outputSampleRate = 16000

type BeepDecoder struct{}

func NewBeepDecoder() *BeepDecoder {
	return &BeepDecoder{}
}

func (d *BeepDecoder) Decode(path string) (PCMInput, error) {
	file, err := os.Open(path)
	if err != nil {
		return PCMInput{}, fmt.Errorf("could not open the audio file: %w", err)
	}

	streamer, format, err := decodeByExtension(path, file)
	if err != nil {
		_ = file.Close()
		return PCMInput{}, err
	}
	defer streamer.Close()

	resampled := beep.Resample(4, format.SampleRate, beep.SampleRate(outputSampleRate), streamer)
	samples := streamMono(resampled)
	if err := resampled.Err(); err != nil {
		return PCMInput{}, fmt.Errorf("could not decode the audio: %w", err)
	}

	return PCMInput{
		Samples:    samples,
		SampleRate: outputSampleRate,
		DurationMS: int64(len(samples)) * 1000 / outputSampleRate,
	}, nil
}

func decodeByExtension(path string, file *os.File) (beep.StreamSeekCloser, beep.Format, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav":
		streamer, format, err := wav.Decode(file)
		if err != nil {
			return nil, beep.Format{}, fmt.Errorf("could not read the WAV file: %w", err)
		}
		return streamer, format, nil
	case ".mp3":
		streamer, format, err := mp3.Decode(file)
		if err != nil {
			return nil, beep.Format{}, fmt.Errorf("could not read the MP3 file: %w", err)
		}
		return streamer, format, nil
	default:
		return nil, beep.Format{}, fmt.Errorf("unsupported audio file %q. Choose an MP3 or WAV file", filepath.Base(path))
	}
}

func streamMono(streamer beep.Streamer) []float32 {
	buffer := make([][2]float64, 1024)
	samples := make([]float32, 0)

	for {
		n, ok := streamer.Stream(buffer)
		for _, frame := range buffer[:n] {
			mono := (frame[0] + frame[1]) / 2
			samples = append(samples, float32(clamp(mono)))
		}
		if !ok {
			break
		}
	}

	return samples
}

func clamp(sample float64) float64 {
	if sample < -1 {
		return -1
	}
	if sample > 1 {
		return 1
	}
	return sample
}
