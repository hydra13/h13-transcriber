package engine

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
)

func TestFakeEngineTranscribeReturnsConfiguredSegments(t *testing.T) {
	expected := []domain.TranscriptSegment{
		{ID: "segment-001", StartMS: 0, EndMS: 1200, Text: "hello"},
		{ID: "segment-002", StartMS: 1200, EndMS: 2400, Text: "world"},
	}

	engine := NewFakeEngine(expected)
	got, err := engine.Transcribe(context.Background(), audio.PCMInput{}, TranscriptionOptions{}, nil)
	if err != nil {
		t.Fatalf("Transcribe returned error: %v", err)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("Transcribe() = %#v, want %#v", got, expected)
	}
}

func TestFakeEngineLoadModelReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := NewFakeEngine(nil).LoadModel(ctx, domain.ModelInfo{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("LoadModel() error = %v, want %v", err, context.Canceled)
	}
}

func TestFakeEngineTranscribeReturnsContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := NewFakeEngine([]domain.TranscriptSegment{{ID: "segment-001"}}).Transcribe(ctx, audio.PCMInput{}, TranscriptionOptions{}, nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Transcribe() error = %v, want %v", err, context.Canceled)
	}
	if got != nil {
		t.Fatalf("Transcribe() segments = %#v, want nil", got)
	}
}

func TestFakeEngineTranscribeEmitsProgress(t *testing.T) {
	var events []domain.ProgressEvent

	_, err := NewFakeEngine(nil).Transcribe(context.Background(), audio.PCMInput{}, TranscriptionOptions{}, func(event domain.ProgressEvent) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("Transcribe returned error: %v", err)
	}

	if len(events) != 1 {
		t.Fatalf("progress event count = %d, want 1", len(events))
	}
	if events[0].Kind != "transcription" || events[0].Progress != 1 {
		t.Fatalf("progress event = %#v, want transcription progress 1", events[0])
	}
}

func TestNormalizeLanguageDefaultsBlankToAuto(t *testing.T) {
	tests := []struct {
		name     string
		language string
		want     string
	}{
		{name: "empty", language: "", want: "auto"},
		{name: "whitespace", language: " \t\n", want: "auto"},
		{name: "explicit", language: "ru", want: "ru"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeLanguage(tt.language); got != tt.want {
				t.Fatalf("normalizeLanguage(%q) = %q, want %q", tt.language, got, tt.want)
			}
		})
	}
}
