package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"

	whisper "github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper"
)

type WhisperEngine struct {
	mu      sync.Mutex
	modelID string
	model   whisper.Model
}

var _ TranscriptionEngine = (*WhisperEngine)(nil)

func NewWhisperEngine() *WhisperEngine {
	return &WhisperEngine{}
}

func (engine *WhisperEngine) ID() string {
	return "whisper.cpp"
}

func (engine *WhisperEngine) LoadModel(ctx context.Context, model domain.ModelInfo) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if strings.TrimSpace(model.Path) == "" {
		return errors.New("model path is required")
	}

	engine.mu.Lock()
	defer engine.mu.Unlock()

	if engine.model != nil && engine.modelID == model.ID {
		return nil
	}

	loaded, err := whisper.New(model.Path)
	if err != nil {
		return fmt.Errorf("load whisper model %q: %w", model.Path, err)
	}

	if engine.model != nil {
		if err := engine.model.Close(); err != nil {
			loaded.Close()
			return fmt.Errorf("close previous whisper model: %w", err)
		}
	}

	engine.model = loaded
	engine.modelID = model.ID
	return nil
}

func (engine *WhisperEngine) Transcribe(ctx context.Context, input audio.PCMInput, options TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	engine.mu.Lock()
	defer engine.mu.Unlock()

	if engine.model == nil {
		return nil, errors.New("whisper model is not loaded")
	}

	whisperContext, err := engine.model.NewContext()
	if err != nil {
		return nil, fmt.Errorf("create whisper context: %w", err)
	}

	if err := applyOptions(whisperContext, options); err != nil {
		return nil, err
	}

	emitProgress(progress, 0, "starting transcription")
	err = whisperContext.Process(
		input.Samples,
		func() bool {
			return ctx.Err() == nil
		},
		nil,
		func(percent int) {
			emitProgress(progress, float64(percent)/100, "transcribing")
		},
	)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, fmt.Errorf("process whisper audio: %w", err)
	}

	segments, err := collectSegments(whisperContext)
	if err != nil {
		return nil, err
	}
	emitProgress(progress, 1, "transcription complete")

	return segments, nil
}

func (engine *WhisperEngine) Close() error {
	engine.mu.Lock()
	defer engine.mu.Unlock()

	if engine.model == nil {
		return nil
	}

	err := engine.model.Close()
	engine.model = nil
	engine.modelID = ""
	return err
}

func applyOptions(ctx whisper.Context, options TranscriptionOptions) error {
	language := normalizeLanguage(options.Language)
	if err := ctx.SetLanguage(language); err != nil {
		return fmt.Errorf("set whisper language %q: %w", language, err)
	}

	ctx.SetTranslate(options.TranslateToEnglish)
	ctx.SetThreads(uint(runtime.NumCPU()))

	if prompt := strings.TrimSpace(options.InitialPrompt); prompt != "" {
		ctx.SetInitialPrompt(prompt)
	}

	if options.UseBeamSearch {
		beamSize := options.BeamSize
		if beamSize <= 0 {
			beamSize = 5
		}
		// The high-level Go binding creates greedy contexts and only exposes beam size.
		ctx.SetBeamSize(beamSize)
	}

	return nil
}

func normalizeLanguage(language string) string {
	if language := strings.TrimSpace(language); language != "" {
		return language
	}
	return "auto"
}

func collectSegments(ctx whisper.Context) ([]domain.TranscriptSegment, error) {
	var segments []domain.TranscriptSegment

	for {
		segment, err := ctx.NextSegment()
		if errors.Is(err, io.EOF) {
			return segments, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read whisper segment: %w", err)
		}

		segments = append(segments, domain.TranscriptSegment{
			ID:      fmt.Sprintf("segment-%03d", len(segments)+1),
			StartMS: segment.Start.Milliseconds(),
			EndMS:   segment.End.Milliseconds(),
			Text:    strings.TrimSpace(segment.Text),
		})
	}
}

func emitProgress(progress func(domain.ProgressEvent), value float64, message string) {
	if progress == nil {
		return
	}

	progress(domain.ProgressEvent{
		Kind:     "transcription",
		Progress: value,
		Message:  message,
	})
}
