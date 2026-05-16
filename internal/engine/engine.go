package engine

import (
	"context"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
)

type TranscriptionOptions struct {
	Language           string
	TranslateToEnglish bool
	SuppressBlank      bool
	UseBeamSearch      bool
	BeamSize           int
	InitialPrompt      string
}

type TranscriptionEngine interface {
	ID() string
	LoadModel(ctx context.Context, model domain.ModelInfo) error
	Transcribe(ctx context.Context, input audio.PCMInput, options TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error)
	Close() error
}
