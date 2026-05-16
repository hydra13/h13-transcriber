package engine

import (
	"context"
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
