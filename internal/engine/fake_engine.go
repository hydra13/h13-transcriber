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

func (engine *FakeEngine) LoadModel(ctx context.Context, _ domain.ModelInfo) error {
	return ctx.Err()
}

func (engine *FakeEngine) Transcribe(ctx context.Context, _ audio.PCMInput, _ TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	emitProgress(progress, 1, "Transcription complete")

	return append([]domain.TranscriptSegment(nil), engine.segments...), nil
}

func (engine *FakeEngine) Close() error {
	return nil
}
