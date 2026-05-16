package transcription

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/engine"
	"H13Transcriber/internal/session"
)

type fakeDecoder struct {
	input audio.PCMInput
	err   error
	paths []string
}

func (decoder *fakeDecoder) Decode(path string) (audio.PCMInput, error) {
	decoder.paths = append(decoder.paths, path)
	if decoder.err != nil {
		return audio.PCMInput{}, decoder.err
	}
	return decoder.input, nil
}

func TestServiceTranscribeCreatesAndSavesSession(t *testing.T) {
	dir := t.TempDir()
	decoder := &fakeDecoder{input: audio.PCMInput{Samples: []float32{0.1, 0.2}, SampleRate: 16000, DurationMS: 2000}}
	segments := []domain.TranscriptSegment{
		{ID: "segment-001", StartMS: 0, EndMS: 1000, Text: "hello"},
		{ID: "segment-002", StartMS: 1000, EndMS: 2000, Text: "world"},
	}
	service := NewService(decoder, engine.NewFakeEngine(segments), session.NewStore(dir))
	request := Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
		Options: engine.TranscriptionOptions{
			Language: "en",
		},
	}

	var events []domain.ProgressEvent
	got, err := service.Transcribe(context.Background(), request, func(event domain.ProgressEvent) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("Transcribe() error = %v", err)
	}

	if got.ID == "" {
		t.Fatal("session ID is empty")
	}
	if got.SourcePath != request.Source.Path || got.SourceName != request.Source.Name {
		t.Fatalf("source = (%q, %q), want (%q, %q)", got.SourcePath, got.SourceName, request.Source.Path, request.Source.Name)
	}
	if got.ModelID != request.Model.ID || got.ModelName != request.Model.Name {
		t.Fatalf("model = (%q, %q), want (%q, %q)", got.ModelID, got.ModelName, request.Model.ID, request.Model.Name)
	}
	if got.EngineID != "fake" {
		t.Fatalf("EngineID = %q, want fake", got.EngineID)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatalf("timestamps must be set: CreatedAt=%s UpdatedAt=%s", got.CreatedAt, got.UpdatedAt)
	}
	if got.UpdatedAt.Before(got.CreatedAt) {
		t.Fatalf("UpdatedAt %s before CreatedAt %s", got.UpdatedAt, got.CreatedAt)
	}
	if len(decoder.paths) != 1 || decoder.paths[0] != request.Source.Path {
		t.Fatalf("decoder paths = %v, want [%q]", decoder.paths, request.Source.Path)
	}
	if len(events) == 0 {
		t.Fatal("progress callback was not called")
	}
	if len(got.Original) != len(segments) || len(got.Edited) != len(segments) {
		t.Fatalf("segments = original:%d edited:%d, want %d", len(got.Original), len(got.Edited), len(segments))
	}

	loaded, err := session.NewStore(dir).Load(got.ID)
	if err != nil {
		t.Fatalf("Load(saved session) error = %v", err)
	}
	if loaded.ID != got.ID {
		t.Fatalf("loaded ID = %q, want %q", loaded.ID, got.ID)
	}
}

func TestServiceTranscribeReturnsIndependentOriginalAndEditedSlices(t *testing.T) {
	service := NewService(
		&fakeDecoder{},
		engine.NewFakeEngine([]domain.TranscriptSegment{{ID: "segment-001", Text: "original"}}),
		session.NewStore(t.TempDir()),
	)

	got, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if err != nil {
		t.Fatalf("Transcribe() error = %v", err)
	}

	got.Edited[0].Text = "edited"
	if got.Original[0].Text != "original" {
		t.Fatalf("mutating Edited changed Original to %q", got.Original[0].Text)
	}

	got.Original[0].Text = "changed original"
	if got.Edited[0].Text != "edited" {
		t.Fatalf("mutating Original changed Edited to %q", got.Edited[0].Text)
	}
}

func TestServiceTranscribePropagatesDecoderError(t *testing.T) {
	wantErr := errors.New("decode failed")
	service := NewService(&fakeDecoder{err: wantErr}, engine.NewFakeEngine(nil), session.NewStore(t.TempDir()))

	_, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/broken.wav", Name: "broken.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Transcribe() error = %v, want %v", err, wantErr)
	}
}

func TestServiceTranscribePropagatesStoreError(t *testing.T) {
	blockingFile := filepath.Join(t.TempDir(), "sessions")
	if err := os.WriteFile(blockingFile, []byte("not a directory"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	service := NewService(&fakeDecoder{}, engine.NewFakeEngine(nil), session.NewStore(blockingFile))

	_, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if err == nil {
		t.Fatal("Transcribe() error = nil, want store error")
	}
}
