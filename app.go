package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/engine"
	"H13Transcriber/internal/modelcatalog"
	"H13Transcriber/internal/models"
	"H13Transcriber/internal/paths"
	"H13Transcriber/internal/session"
	"H13Transcriber/internal/transcription"
)

type App struct {
	ctx             context.Context
	initialPath     string
	modelManager    *models.Manager
	service         *transcription.Service
	transcriptionMu sync.Mutex
	transcription   map[string]context.CancelFunc
}

func NewApp(initialPath string) *App {
	return &App{
		initialPath:   initialPath,
		transcription: make(map[string]context.CancelFunc),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}

	dirs := paths.ForBase(base)
	a.modelManager = models.NewManager(dirs.Models, modelcatalog.DefaultWhisperModels())
	a.service = transcription.NewService(
		audio.NewBeepDecoder(),
		engine.NewWhisperEngine(),
		session.NewStore(dirs.Sessions),
	)
}

func (a *App) shutdown(ctx context.Context) {
	a.cancelAllTranscriptions()
	if a.modelManager != nil {
		a.modelManager.CancelAll()
	}
	if a.service != nil {
		_ = a.service.Close()
	}
}

func (a *App) GetInitialInput() (*domain.AudioSource, error) {
	if strings.TrimSpace(a.initialPath) == "" {
		return nil, nil
	}
	return a.OpenAudioFile(a.initialPath)
}

func (a *App) OpenAudioFile(path string) (*domain.AudioSource, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("audio path %q is a directory", path)
	}
	if !isSupportedAudio(path) {
		return nil, fmt.Errorf("unsupported audio extension %q", filepath.Ext(path))
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}

	return &domain.AudioSource{
		Path: absPath,
		Name: filepath.Base(absPath),
		Size: info.Size(),
	}, nil
}

func (a *App) PickAudioFile() (*domain.AudioSource, error) {
	if a.ctx == nil {
		return nil, fmt.Errorf("app is not started")
	}

	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose MP3 or WAV audio",
		Filters: []runtime.FileFilter{
			{DisplayName: "Audio files (*.mp3, *.wav)", Pattern: "*.mp3;*.wav"},
		},
	})
	if err != nil {
		return nil, err
	}
	if path == "" {
		return nil, nil
	}
	return a.OpenAudioFile(path)
}

func (a *App) ListModels() ([]domain.ModelInfo, error) {
	if a.modelManager == nil {
		return nil, fmt.Errorf("model manager is not initialized")
	}
	return a.modelManager.ListModels()
}

func (a *App) DownloadModel(modelID string) error {
	if a.ctx == nil {
		return fmt.Errorf("app is not started")
	}
	if a.modelManager == nil {
		return fmt.Errorf("model manager is not initialized")
	}

	go func() {
		err := a.modelManager.Download(a.ctx, modelID, func(event domain.ProgressEvent) {
			runtime.EventsEmit(a.ctx, "model-download-progress", event)
		})
		if err != nil {
			if errors.Is(err, context.Canceled) {
				runtime.EventsEmit(a.ctx, "model-download-canceled", map[string]string{
					"modelId": modelID,
				})
				return
			}
			runtime.EventsEmit(a.ctx, "model-download-error", map[string]string{
				"modelId": modelID,
				"error":   err.Error(),
			})
		}
	}()
	return nil
}

func (a *App) CancelModelDownload(modelID string) {
	if a.modelManager == nil {
		return
	}
	a.modelManager.Cancel(modelID)
}

func (a *App) CancelTranscription(jobID string) {
	if strings.TrimSpace(jobID) == "" {
		return
	}
	a.cancelTranscription(jobID)
}

func (a *App) Transcribe(source domain.AudioSource, model domain.ModelInfo) (domain.TranscriptSession, error) {
	if a.ctx == nil {
		return domain.TranscriptSession{}, fmt.Errorf("app is not started")
	}
	if a.service == nil {
		return domain.TranscriptSession{}, fmt.Errorf("transcription service is not initialized")
	}

	jobID := uuid.NewString()
	jobCtx, cleanup := a.registerTranscriptionCancel(a.ctx, jobID)
	defer cleanup()

	started := time.Now()
	transcript, err := a.service.Transcribe(jobCtx, transcription.Request{
		Source: source,
		Model:  model,
	}, func(event domain.ProgressEvent) {
		event.JobID = jobID
		runtime.EventsEmit(a.ctx, "transcription-progress", event)
	})
	if err != nil {
		return domain.TranscriptSession{}, err
	}

	runtime.EventsEmit(a.ctx, "transcription-progress", domain.ProgressEvent{
		JobID:    jobID,
		Kind:     "transcription",
		Progress: 1,
		Message:  time.Since(started).String(),
	})
	return transcript, nil
}

func (a *App) registerTranscriptionCancel(ctx context.Context, jobID string) (context.Context, func()) {
	jobCtx, cancel := context.WithCancel(ctx)

	a.transcriptionMu.Lock()
	if a.transcription == nil {
		a.transcription = make(map[string]context.CancelFunc)
	}
	a.transcription[jobID] = cancel
	a.transcriptionMu.Unlock()

	return jobCtx, func() {
		a.transcriptionMu.Lock()
		delete(a.transcription, jobID)
		a.transcriptionMu.Unlock()
		cancel()
	}
}

func (a *App) cancelTranscription(jobID string) bool {
	a.transcriptionMu.Lock()
	cancel := a.transcription[jobID]
	a.transcriptionMu.Unlock()

	if cancel == nil {
		return false
	}
	cancel()
	return true
}

func (a *App) cancelAllTranscriptions() {
	a.transcriptionMu.Lock()
	cancels := make([]context.CancelFunc, 0, len(a.transcription))
	for _, cancel := range a.transcription {
		cancels = append(cancels, cancel)
	}
	a.transcriptionMu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
}

func isSupportedAudio(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".wav":
		return true
	default:
		return false
	}
}
