package main

import (
	"context"
	"errors"
	"fmt"
	"log"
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
	runCtx          context.Context
	runCancel       context.CancelFunc
	initialPath     string
	modelManager    *models.Manager
	sessionStore    *session.Store
	service         transcriptionService
	emitEvent       eventEmitter
	saveFileDialog  saveFileDialog
	now             func() time.Time
	lifecycleMu     sync.Mutex
	shuttingDown    bool
	transcriptionMu sync.Mutex
	transcription   map[string]context.CancelFunc
	jobs            sync.WaitGroup

	jobWaitTimeout      time.Duration
	serviceCloseTimeout time.Duration
}

type transcriptionService interface {
	Transcribe(context.Context, transcription.Request, func(domain.ProgressEvent)) (domain.TranscriptSession, error)
	Close(context.Context) error
}

type eventEmitter func(context.Context, string, ...interface{})
type saveFileDialog func(context.Context, runtime.SaveDialogOptions) (string, error)

var errAppShuttingDown = errors.New("the app is shutting down")

type TranscriptionJob struct {
	ID string `json:"id"`
}

type TranscribeOptions struct {
	Language string `json:"language"`
}

type TranscriptionStartedEvent struct {
	JobID  string             `json:"jobId"`
	Source domain.AudioSource `json:"source"`
	Model  domain.ModelInfo   `json:"model"`
}

type TranscriptionCompleteEvent struct {
	JobID   string                   `json:"jobId"`
	Session domain.TranscriptSession `json:"session"`
}

type TranscriptionCanceledEvent struct {
	JobID string `json:"jobId"`
}

type TranscriptionErrorEvent struct {
	JobID string `json:"jobId"`
	Error string `json:"error"`
}

func NewApp(initialPath string) *App {
	return &App{
		initialPath:    initialPath,
		emitEvent:      runtime.EventsEmit,
		saveFileDialog: runtime.SaveFileDialog,
		now:            time.Now,
		transcription:  make(map[string]context.CancelFunc),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.runCtx, a.runCancel = context.WithCancel(ctx)
	a.lifecycleMu.Lock()
	a.shuttingDown = false
	a.lifecycleMu.Unlock()

	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}

	dirs := paths.ForBase(base)
	a.modelManager = models.NewManager(dirs.Models, modelcatalog.DefaultWhisperModels())
	a.sessionStore = session.NewStore(dirs.Sessions)
	a.service = transcription.NewService(
		audio.NewBeepDecoder(),
		engine.NewWhisperEngine(),
		a.sessionStore,
	)
}

func (a *App) shutdown(ctx context.Context) {
	a.lifecycleMu.Lock()
	if !a.shuttingDown {
		a.shuttingDown = true
	}
	runCancel := a.runCancel
	a.lifecycleMu.Unlock()

	if runCancel != nil {
		runCancel()
	}
	a.cancelAllTranscriptions()
	if a.modelManager != nil {
		a.modelManager.CancelAll()
	}
	if !a.waitForJobs(a.effectiveJobWaitTimeout()) {
		log.Printf("timed out waiting for background jobs to stop")
	}
	if a.service != nil {
		closeCtx := ctx
		if closeCtx == nil {
			closeCtx = context.Background()
		}
		var cancel context.CancelFunc
		closeCtx, cancel = context.WithTimeout(closeCtx, a.effectiveServiceCloseTimeout())
		defer cancel()
		if err := a.service.Close(closeCtx); err != nil {
			log.Printf("close transcription service: %v", err)
		}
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
		return nil, fmt.Errorf("%q is a folder. Choose an MP3 or WAV file", path)
	}
	if !isSupportedAudio(path) {
		return nil, fmt.Errorf("%q is not an MP3 or WAV file", filepath.Base(path))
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
		return nil, errors.New("the app is not ready yet")
	}

	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose an MP3 or WAV file",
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

func (a *App) SaveTranscript(transcript domain.TranscriptSession) error {
	return a.effectiveSessionStore().Save(transcript)
}

func (a *App) ExportMarkdown(transcript domain.TranscriptSession) (string, error) {
	if a.ctx == nil {
		return "", errors.New("the app is not ready yet")
	}
	if err := a.SaveTranscript(transcript); err != nil {
		return "", err
	}

	target, err := a.effectiveSaveFileDialog()(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export transcript as Markdown",
		DefaultFilename: defaultMarkdownFilename(transcript),
		Filters: []runtime.FileFilter{
			{DisplayName: "Markdown files (*.md)", Pattern: "*.md"},
		},
	})
	if err != nil {
		return "", err
	}
	if target == "" {
		return "", nil
	}

	markdown := domain.RenderMarkdown(transcript, a.effectiveNow()())
	if err := os.WriteFile(target, []byte(markdown), 0o644); err != nil {
		return "", fmt.Errorf("could not write the Markdown file: %w", err)
	}
	return target, nil
}

func (a *App) ListModels() ([]domain.ModelInfo, error) {
	if a.modelManager == nil {
		return nil, errors.New("the model catalog is not ready yet")
	}
	return a.modelManager.ListModels()
}

func (a *App) DownloadModel(modelID string) error {
	if a.ctx == nil {
		return errors.New("the app is not ready yet")
	}
	if a.modelManager == nil {
		return errors.New("the model catalog is not ready yet")
	}
	done, jobCtx, ok := a.beginJob()
	if !ok {
		return errAppShuttingDown
	}

	go func() {
		defer done()

		err := a.modelManager.Download(jobCtx, modelID, func(event domain.ProgressEvent) {
			a.emit("model-download-progress", event)
		})
		if err != nil {
			if errors.Is(err, context.Canceled) {
				a.emit("model-download-canceled", map[string]string{
					"modelId": modelID,
				})
				return
			}
			a.emit("model-download-error", map[string]string{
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

func (a *App) Transcribe(source domain.AudioSource, model domain.ModelInfo, options TranscribeOptions) (TranscriptionJob, error) {
	if a.ctx == nil {
		return TranscriptionJob{}, errors.New("the app is not ready yet")
	}
	if a.service == nil {
		return TranscriptionJob{}, errors.New("the transcription service is not ready yet")
	}

	jobID := uuid.NewString()
	jobCtx, cleanup, done, ok := a.beginTranscriptionJob(jobID)
	if !ok {
		return TranscriptionJob{}, errAppShuttingDown
	}

	a.emit("transcription-started", TranscriptionStartedEvent{
		JobID:  jobID,
		Source: source,
		Model:  model,
	})

	go func() {
		defer done()
		defer cleanup()

		started := time.Now()
		transcript, err := a.service.Transcribe(jobCtx, transcription.Request{
			Source: source,
			Model:  model,
			Options: engine.TranscriptionOptions{
				Language: strings.TrimSpace(options.Language),
			},
		}, func(event domain.ProgressEvent) {
			event.JobID = jobID
			a.emit("transcription-progress", event)
		})
		if err != nil {
			if errors.Is(err, context.Canceled) {
				a.emit("transcription-canceled", TranscriptionCanceledEvent{JobID: jobID})
				return
			}
			a.emit("transcription-error", TranscriptionErrorEvent{JobID: jobID, Error: err.Error()})
			return
		}

		a.emit("transcription-progress", domain.ProgressEvent{
			JobID:    jobID,
			Kind:     "transcription",
			Progress: 1,
			Message:  "Transcription finished in " + time.Since(started).Round(time.Millisecond).String(),
		})
		a.emit("transcription-complete", TranscriptionCompleteEvent{
			JobID:   jobID,
			Session: transcript,
		})
	}()
	return TranscriptionJob{ID: jobID}, nil
}

func (a *App) beginJob() (func(), context.Context, bool) {
	a.lifecycleMu.Lock()
	defer a.lifecycleMu.Unlock()

	if a.shuttingDown {
		return nil, nil, false
	}
	a.jobs.Add(1)
	return a.jobs.Done, a.runContextLocked(), true
}

func (a *App) beginTranscriptionJob(jobID string) (context.Context, func(), func(), bool) {
	a.lifecycleMu.Lock()
	defer a.lifecycleMu.Unlock()

	if a.shuttingDown {
		return nil, nil, nil, false
	}

	jobCtx, cancel := context.WithCancel(a.runContextLocked())
	a.transcriptionMu.Lock()
	if a.transcription == nil {
		a.transcription = make(map[string]context.CancelFunc)
	}
	a.transcription[jobID] = cancel
	a.transcriptionMu.Unlock()
	a.jobs.Add(1)

	cleanup := func() {
		a.transcriptionMu.Lock()
		delete(a.transcription, jobID)
		a.transcriptionMu.Unlock()
		cancel()
	}
	return jobCtx, cleanup, a.jobs.Done, true
}

func (a *App) runContextLocked() context.Context {
	if a.runCtx != nil {
		return a.runCtx
	}
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

func (a *App) effectiveSessionStore() *session.Store {
	if a.sessionStore != nil {
		return a.sessionStore
	}
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = os.TempDir()
	}
	return session.NewStore(paths.ForBase(base).Sessions)
}

func (a *App) effectiveSaveFileDialog() saveFileDialog {
	if a.saveFileDialog != nil {
		return a.saveFileDialog
	}
	return runtime.SaveFileDialog
}

func (a *App) effectiveNow() func() time.Time {
	if a.now != nil {
		return a.now
	}
	return time.Now
}

func (a *App) effectiveJobWaitTimeout() time.Duration {
	if a.jobWaitTimeout > 0 {
		return a.jobWaitTimeout
	}
	return 5 * time.Second
}

func (a *App) effectiveServiceCloseTimeout() time.Duration {
	if a.serviceCloseTimeout > 0 {
		return a.serviceCloseTimeout
	}
	return 5 * time.Second
}

func (a *App) emit(eventName string, data ...interface{}) {
	if a.emitEvent == nil || a.ctx == nil {
		return
	}
	a.emitEvent(a.ctx, eventName, data...)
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

func (a *App) waitForJobs(timeout time.Duration) bool {
	done := make(chan struct{})
	go func() {
		a.jobs.Wait()
		close(done)
	}()

	select {
	case <-done:
		return true
	case <-time.After(timeout):
		return false
	}
}

func defaultMarkdownFilename(transcript domain.TranscriptSession) string {
	name := strings.TrimSpace(transcript.SourceName)
	if name == "" {
		name = strings.TrimSpace(transcript.SourcePath)
	}
	name = strings.TrimSpace(filepath.Base(name))
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	if strings.TrimSpace(stem) == "" {
		stem = "transcript"
	}
	return stem + ".md"
}

func isSupportedAudio(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mp3", ".wav":
		return true
	default:
		return false
	}
}
