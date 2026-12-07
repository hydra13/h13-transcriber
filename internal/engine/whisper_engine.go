package engine

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"

	whisper "github.com/ggerganov/whisper.cpp/bindings/go"
)

type WhisperEngine struct {
	mu        sync.Mutex
	modelID   string
	modelPath string
	model     *whisper.Context
}

var whisperFullMu sync.Mutex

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
		return errors.New("the model file path is missing")
	}

	engine.mu.Lock()
	defer engine.mu.Unlock()

	modelPath := strings.TrimSpace(model.Path)
	if engine.hasLoadedModel(model) {
		return nil
	}

	loaded := whisper.Whisper_init(modelPath)
	if loaded == nil {
		return fmt.Errorf("could not load the Whisper model from %q", modelPath)
	}
	if err := ctx.Err(); err != nil {
		loaded.Whisper_free()
		return err
	}

	if engine.model != nil {
		engine.model.Whisper_free()
	}

	engine.model = loaded
	engine.modelID = model.ID
	engine.modelPath = modelPath
	return nil
}

func (engine *WhisperEngine) Transcribe(ctx context.Context, input audio.PCMInput, options TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := validatePCMInput(input); err != nil {
		return nil, err
	}

	engine.mu.Lock()
	defer engine.mu.Unlock()

	if engine.model == nil {
		return nil, errors.New("no Whisper model is loaded")
	}

	params := engine.model.Whisper_full_default_params(samplingStrategy(options))
	applyDefaultParams(&params)
	cleanup, err := applyOptions(&params, options)
	if err != nil {
		return nil, err
	}
	if cleanup != nil {
		defer cleanup()
	}
	abortCleanup := setAbortCallback(&params, ctx)
	defer abortCleanup()

	emitProgress(progress, 0, "Starting transcription")
	whisperFullMu.Lock()
	defer whisperFullMu.Unlock()

	err = engine.model.Whisper_full(
		params,
		input.Samples,
		func() bool {
			return ctx.Err() == nil
		},
		nil,
		func(percent int) {
			emitProgress(progress, float64(percent)/100, "Transcribing")
		},
	)
	if ctxErr := ctx.Err(); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, fmt.Errorf("Whisper could not process the audio: %w", err)
	}

	segments := collectSegments(engine.model)
	emitProgress(progress, 1, "Transcription complete")

	return segments, nil
}

func (engine *WhisperEngine) Close() error {
	engine.mu.Lock()
	defer engine.mu.Unlock()

	if engine.model == nil {
		return nil
	}

	engine.model.Whisper_free()
	engine.model = nil
	engine.modelID = ""
	engine.modelPath = ""
	return nil
}

func (engine *WhisperEngine) hasLoadedModel(model domain.ModelInfo) bool {
	return engine.model != nil && modelCacheMatches(engine.modelID, engine.modelPath, model)
}

func modelCacheMatches(loadedID, loadedPath string, model domain.ModelInfo) bool {
	return loadedID == model.ID && loadedPath == strings.TrimSpace(model.Path)
}

func validatePCMInput(input audio.PCMInput) error {
	if len(input.Samples) == 0 {
		return errors.New("the audio contains no samples")
	}
	if input.SampleRate != whisper.SampleRate {
		return fmt.Errorf("Whisper requires a sample rate of %d Hz, but the audio is %d Hz", whisper.SampleRate, input.SampleRate)
	}
	return nil
}

func applyDefaultParams(params *whisper.Params) {
	params.SetTranslate(false)
	params.SetPrintSpecial(false)
	params.SetPrintProgress(false)
	params.SetPrintRealtime(false)
	params.SetPrintTimestamps(false)
	params.SetThreads(runtime.NumCPU())
	params.SetNoContext(true)
}

func applyOptions(params *whisper.Params, options TranscriptionOptions) (func(), error) {
	language := normalizeLanguage(options.Language)
	if language == "auto" {
		if err := params.SetLanguage(-1); err != nil {
			return nil, fmt.Errorf("could not enable automatic language detection: %w", err)
		}
	} else {
		languageID := whisperLangID(language)
		if languageID < 0 {
			return nil, fmt.Errorf("Whisper does not support the language %q", language)
		}
		if err := params.SetLanguage(languageID); err != nil {
			return nil, fmt.Errorf("could not set the transcription language to %q: %w", language, err)
		}
	}

	params.SetTranslate(options.TranslateToEnglish)
	params.SetThreads(runtime.NumCPU())

	var cleanup func()
	if prompt := strings.TrimSpace(options.InitialPrompt); prompt != "" {
		cleanup = setInitialPrompt(params, prompt)
	}

	if size := beamSize(options); size > 0 {
		params.SetBeamSize(size)
	}

	return cleanup, nil
}

func samplingStrategy(options TranscriptionOptions) whisper.SamplingStrategy {
	if options.UseBeamSearch {
		return whisper.SAMPLING_BEAM_SEARCH
	}
	return whisper.SAMPLING_GREEDY
}

func beamSize(options TranscriptionOptions) int {
	if !options.UseBeamSearch {
		return 0
	}
	if options.BeamSize > 0 {
		return options.BeamSize
	}
	return 5
}

func normalizeLanguage(language string) string {
	if language := strings.TrimSpace(language); language != "" {
		return language
	}
	return "auto"
}

func collectSegments(ctx *whisper.Context) []domain.TranscriptSegment {
	segments := make([]domain.TranscriptSegment, 0, ctx.Whisper_full_n_segments())

	for i := 0; i < ctx.Whisper_full_n_segments(); i++ {
		segments = append(segments, domain.TranscriptSegment{
			ID:      fmt.Sprintf("segment-%03d", len(segments)+1),
			StartMS: ctx.Whisper_full_get_segment_t0(i) * 10,
			EndMS:   ctx.Whisper_full_get_segment_t1(i) * 10,
			Text:    strings.TrimSpace(ctx.Whisper_full_get_segment_text(i)),
		})
	}

	return segments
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
