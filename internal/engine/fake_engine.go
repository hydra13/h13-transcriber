package engine

import (
	"context"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
)

type FakeEngine struct {
	segments []domain.TranscriptSegment
}

var _ TranscriptionEngine = (*FakeEngine)(nil)

func NewFakeEngine(segments []domain.TranscriptSegment) *FakeEngine {
	return &FakeEngine{segments: append([]domain.TranscriptSegment(nil), segments...)}
}

func (engine *FakeEngine) ID() string {
	return "fake"
}

func (engine *FakeEngine) LoadModel(context.Context, domain.ModelInfo) error {
	return nil
}

func (engine *FakeEngine) Transcribe(context.Context, audio.PCMInput, TranscriptionOptions, func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	return append([]domain.TranscriptSegment(nil), engine.segments...), nil
}

func (engine *FakeEngine) Close() error {
	return nil
}
