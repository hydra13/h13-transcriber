package engine

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"

	whisper "github.com/ggerganov/whisper.cpp/bindings/go"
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

func TestFakeEngineCopiesSegments(t *testing.T) {
	source := []domain.TranscriptSegment{{ID: "segment-001", Text: "original"}}

	engine := NewFakeEngine(source)
	source[0].Text = "mutated source"

	got, err := engine.Transcribe(context.Background(), audio.PCMInput{}, TranscriptionOptions{}, nil)
	if err != nil {
		t.Fatalf("Transcribe returned error: %v", err)
	}
	if got[0].Text != "original" {
		t.Fatalf("Transcribe()[0].Text = %q, want %q", got[0].Text, "original")
	}

	got[0].Text = "mutated result"

	got, err = engine.Transcribe(context.Background(), audio.PCMInput{}, TranscriptionOptions{}, nil)
	if err != nil {
		t.Fatalf("Transcribe returned error: %v", err)
	}
	if got[0].Text != "original" {
		t.Fatalf("Transcribe()[0].Text after result mutation = %q, want %q", got[0].Text, "original")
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

func TestValidatePCMInputRejectsEmptySamples(t *testing.T) {
	err := validatePCMInput(audio.PCMInput{SampleRate: whisper.SampleRate})
	if err == nil {
		t.Fatal("validatePCMInput() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "samples") {
		t.Fatalf("validatePCMInput() error = %q, want samples message", err)
	}
}

func TestValidatePCMInputRejectsWrongSampleRate(t *testing.T) {
	err := validatePCMInput(audio.PCMInput{Samples: []float32{0}, SampleRate: 44100})
	if err == nil {
		t.Fatal("validatePCMInput() error = nil, want error")
	}
	if !strings.Contains(err.Error(), "sample rate") || !strings.Contains(err.Error(), "16000") {
		t.Fatalf("validatePCMInput() error = %q, want sample rate 16000 message", err)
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

func TestSamplingStrategyUsesBeamSearchWhenRequested(t *testing.T) {
	tests := []struct {
		name    string
		options TranscriptionOptions
		want    whisper.SamplingStrategy
	}{
		{name: "default greedy", options: TranscriptionOptions{}, want: whisper.SAMPLING_GREEDY},
		{name: "beam search", options: TranscriptionOptions{UseBeamSearch: true}, want: whisper.SAMPLING_BEAM_SEARCH},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := samplingStrategy(tt.options); got != tt.want {
				t.Fatalf("samplingStrategy() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBeamSizeDefaultsWhenBeamSearchEnabled(t *testing.T) {
	tests := []struct {
		name    string
		options TranscriptionOptions
		want    int
	}{
		{name: "disabled", options: TranscriptionOptions{}, want: 0},
		{name: "default", options: TranscriptionOptions{UseBeamSearch: true}, want: 5},
		{name: "negative", options: TranscriptionOptions{UseBeamSearch: true, BeamSize: -1}, want: 5},
		{name: "explicit", options: TranscriptionOptions{UseBeamSearch: true, BeamSize: 8}, want: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := beamSize(tt.options); got != tt.want {
				t.Fatalf("beamSize() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestWhisperLangIDUsesSafeCString(t *testing.T) {
	if got := whisperLangID("ru"); got < 0 {
		t.Fatalf("whisperLangID(%q) = %d, want valid language id", "ru", got)
	}
	if got := whisperLangID("not-a-language"); got >= 0 {
		t.Fatalf("whisperLangID(%q) = %d, want invalid language id", "not-a-language", got)
	}
}

func TestApplyOptionsReturnsPromptCleanup(t *testing.T) {
	var params whisper.Params

	cleanup, err := applyOptions(&params, TranscriptionOptions{
		Language:      "en",
		InitialPrompt: " keep this prompt alive ",
	})
	if err != nil {
		t.Fatalf("applyOptions() error = %v", err)
	}
	if cleanup == nil {
		t.Fatal("applyOptions() cleanup = nil, want cleanup for initial prompt")
	}
	if got := params.String(); !strings.Contains(got, "initial_prompt=keep this prompt alive") {
		t.Fatalf("params.String() = %q, want initial prompt", got)
	}

	cleanup()
	if got := params.String(); strings.Contains(got, "keep this prompt alive") {
		t.Fatalf("params.String() after cleanup = %q, want prompt cleared", got)
	}
	cleanup()
}

func TestAbortCallbackReflectsContextCancellation(t *testing.T) {
	var params whisper.Params
	ctx, cancel := context.WithCancel(context.Background())
	cleanup := setAbortCallback(&params, ctx)

	if abortCallbackShouldAbort(&params) {
		t.Fatal("abort callback should not abort before context cancellation")
	}

	cancel()
	if !abortCallbackShouldAbort(&params) {
		t.Fatal("abort callback should abort after context cancellation")
	}

	cleanup()
	if abortCallbackShouldAbort(&params) {
		t.Fatal("abort callback should not abort after cleanup")
	}
	cleanup()
}

func TestWhisperEngineModelCacheRequiresSameIDAndTrimmedPath(t *testing.T) {
	tests := []struct {
		name  string
		model domain.ModelInfo
		want  bool
	}{
		{name: "same id and path", model: domain.ModelInfo{ID: "base", Path: " /models/base.bin "}, want: true},
		{name: "different id", model: domain.ModelInfo{ID: "small", Path: "/models/base.bin"}, want: false},
		{name: "different path", model: domain.ModelInfo{ID: "base", Path: "/models/other.bin"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := modelCacheMatches("base", "/models/base.bin", tt.model); got != tt.want {
				t.Fatalf("modelCacheMatches() = %v, want %v", got, tt.want)
			}
		})
	}
}
