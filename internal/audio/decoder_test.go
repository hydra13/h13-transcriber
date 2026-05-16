package audio

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBeepDecoderDecodeWAVReturnsPCMInput(t *testing.T) {
	path := writeMonoWAVFixture(t, 8000, 120)

	input, err := NewBeepDecoder().Decode(path)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if input.SampleRate != 16000 {
		t.Fatalf("SampleRate = %d, want 16000", input.SampleRate)
	}
	if input.DurationMS <= 0 {
		t.Fatalf("DurationMS = %d, want positive", input.DurationMS)
	}
	if len(input.Samples) == 0 {
		t.Fatal("Samples is empty")
	}
	for i, sample := range input.Samples {
		if sample < -1 || sample > 1 {
			t.Fatalf("Samples[%d] = %f, want within [-1,1]", i, sample)
		}
	}
}

func TestBeepDecoderDecodeRejectsUnsupportedExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audio.flac")
	if err := os.WriteFile(path, []byte("not supported"), 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	_, err := NewBeepDecoder().Decode(path)
	if err == nil {
		t.Fatal("Decode() error = nil, want unsupported extension error")
	}
	if !strings.Contains(strings.ToLower(err.Error()), "unsupported") {
		t.Fatalf("Decode() error = %q, want unsupported extension error", err)
	}
}

func writeMonoWAVFixture(t *testing.T, sampleRate int, durationMS int) string {
	t.Helper()

	sampleCount := sampleRate * durationMS / 1000
	dataSize := sampleCount * 2
	path := filepath.Join(t.TempDir(), "tone.wav")

	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("create fixture: %v", err)
	}
	defer file.Close()

	writeString(t, file, "RIFF")
	writeUint32(t, file, uint32(36+dataSize))
	writeString(t, file, "WAVE")
	writeString(t, file, "fmt ")
	writeUint32(t, file, 16)
	writeUint16(t, file, 1)
	writeUint16(t, file, 1)
	writeUint32(t, file, uint32(sampleRate))
	writeUint32(t, file, uint32(sampleRate*2))
	writeUint16(t, file, 2)
	writeUint16(t, file, 16)
	writeString(t, file, "data")
	writeUint32(t, file, uint32(dataSize))

	for i := 0; i < sampleCount; i++ {
		v := math.Sin(2 * math.Pi * 440 * float64(i) / float64(sampleRate))
		writeUint16(t, file, uint16(int16(v*12000)))
	}

	return path
}

func writeString(t *testing.T, file *os.File, value string) {
	t.Helper()
	if _, err := file.WriteString(value); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

func writeUint16(t *testing.T, file *os.File, value uint16) {
	t.Helper()
	if err := binary.Write(file, binary.LittleEndian, value); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}

func writeUint32(t *testing.T, file *os.File, value uint32) {
	t.Helper()
	if err := binary.Write(file, binary.LittleEndian, value); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
}
