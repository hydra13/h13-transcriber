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
