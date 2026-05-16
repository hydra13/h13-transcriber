package main

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/transcription"
)

func TestOpenAudioFileReturnsNameAndSize(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.wav")
	contents := []byte("audio")
	if err := os.WriteFile(path, contents, 0o644); err != nil {
		t.Fatal(err)
	}

	source, err := NewApp("").OpenAudioFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if source.Path != path {
		t.Fatalf("Path = %q, want %q", source.Path, path)
	}
	if source.Name != "sample.wav" {
		t.Fatalf("Name = %q, want sample.wav", source.Name)
	}
	if source.Size != int64(len(contents)) {
		t.Fatalf("Size = %d, want %d", source.Size, len(contents))
	}
}

func TestOpenAudioFileRejectsDirectory(t *testing.T) {
	_, err := NewApp("").OpenAudioFile(t.TempDir())
	if err == nil {
		t.Fatal("OpenAudioFile() error = nil, want directory rejection")
	}
}

func TestOpenAudioFileRejectsUnsupportedExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("not audio"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := NewApp("").OpenAudioFile(path)
	if err == nil {
		t.Fatal("OpenAudioFile() error = nil, want unsupported extension rejection")
	}
}

func TestOpenAudioFileReturnsAbsolutePathForRelativeInput(t *testing.T) {
	dir := t.TempDir()
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalWD); err != nil {
			t.Fatalf("restore wd: %v", err)
		}
	})
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("sample.mp3", []byte("audio"), 0o644); err != nil {
		t.Fatal(err)
	}

	source, err := NewApp("").OpenAudioFile("sample.mp3")
	if err != nil {
		t.Fatal(err)
	}

	want, err := filepath.Abs("sample.mp3")
	if err != nil {
		t.Fatal(err)
	}
	if source.Path != want {
		t.Fatalf("Path = %q, want %q", source.Path, want)
	}
}

func TestAppTranscriptionCancelRegistryCancelsAndCleansUpJob(t *testing.T) {
	app := NewApp("")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	jobCtx, cleanup := app.registerTranscriptionCancel(ctx, "job-001")
	app.cancelTranscription("job-001")

	if err := jobCtx.Err(); err != context.Canceled {
		t.Fatalf("job context err = %v, want %v", err, context.Canceled)
	}
	cleanup()
	if app.cancelTranscription("job-001") {
		t.Fatal("cancelTranscription() after cleanup = true, want false")
	}
}

func TestAppCancelAllTranscriptionsCancelsEveryRegisteredJob(t *testing.T) {
	app := NewApp("")
	ctxA, cancelA := context.WithCancel(context.Background())
	defer cancelA()
	ctxB, cancelB := context.WithCancel(context.Background())
	defer cancelB()

	jobA, cleanupA := app.registerTranscriptionCancel(ctxA, "job-a")
	defer cleanupA()
	jobB, cleanupB := app.registerTranscriptionCancel(ctxB, "job-b")
	defer cleanupB()

	app.cancelAllTranscriptions()

	if err := jobA.Err(); err != context.Canceled {
		t.Fatalf("job A context err = %v, want %v", err, context.Canceled)
	}
	if err := jobB.Err(); err != context.Canceled {
		t.Fatalf("job B context err = %v, want %v", err, context.Canceled)
	}
}

type blockingTranscriptionService struct {
	started chan context.Context
	release chan struct{}
}

func newBlockingTranscriptionService() *blockingTranscriptionService {
	return &blockingTranscriptionService{
		started: make(chan context.Context, 1),
		release: make(chan struct{}),
	}
}

func (service *blockingTranscriptionService) Transcribe(ctx context.Context, _ transcription.Request, _ func(domain.ProgressEvent)) (domain.TranscriptSession, error) {
	service.started <- ctx
	select {
	case <-ctx.Done():
		return domain.TranscriptSession{}, ctx.Err()
	case <-service.release:
		return domain.TranscriptSession{ID: "session-001"}, nil
	}
}

func (service *blockingTranscriptionService) Close() error {
	close(service.release)
	return nil
}

func TestAppTranscribeReturnsJobImmediatelyAndJobCanBeCanceled(t *testing.T) {
	service := newBlockingTranscriptionService()
	app := NewApp("")
	app.ctx = context.Background()
	app.service = service
	app.emitEvent = func(context.Context, string, ...interface{}) {}

	job, err := app.Transcribe(domain.AudioSource{Path: "sample.wav"}, domain.ModelInfo{ID: "tiny"})
	if err != nil {
		t.Fatal(err)
	}
	if job.ID == "" {
		t.Fatal("Transcribe() job ID is empty")
	}

	var jobCtx context.Context
	select {
	case jobCtx = <-service.started:
	case <-time.After(time.Second):
		t.Fatal("Transcribe() did not start service in background")
	}

	app.CancelTranscription(job.ID)

	select {
	case <-jobCtx.Done():
	case <-time.After(time.Second):
		t.Fatal("CancelTranscription() did not cancel returned job")
	}
}

type shutdownAwareTranscriptionService struct {
	started          chan context.Context
	done             chan struct{}
	closed           chan struct{}
	mu               sync.Mutex
	closedBeforeDone bool
}

func newShutdownAwareTranscriptionService() *shutdownAwareTranscriptionService {
	return &shutdownAwareTranscriptionService{
		started: make(chan context.Context, 1),
		done:    make(chan struct{}),
		closed:  make(chan struct{}),
	}
}

func (service *shutdownAwareTranscriptionService) Transcribe(ctx context.Context, _ transcription.Request, _ func(domain.ProgressEvent)) (domain.TranscriptSession, error) {
	defer close(service.done)
	service.started <- ctx
	<-ctx.Done()
	return domain.TranscriptSession{}, ctx.Err()
}

func (service *shutdownAwareTranscriptionService) Close() error {
	select {
	case <-service.done:
	default:
		service.mu.Lock()
		service.closedBeforeDone = true
		service.mu.Unlock()
		close(service.closed)
		return nil
	}
	close(service.closed)
	return nil
}

func (service *shutdownAwareTranscriptionService) wasClosedBeforeDone() bool {
	service.mu.Lock()
	defer service.mu.Unlock()
	return service.closedBeforeDone
}

func TestAppShutdownCancelsJobsAndWaitsBeforeClosingService(t *testing.T) {
	service := newShutdownAwareTranscriptionService()
	app := NewApp("")
	app.ctx = context.Background()
	app.service = service
	app.emitEvent = func(context.Context, string, ...interface{}) {}

	if _, err := app.Transcribe(domain.AudioSource{Path: "sample.wav"}, domain.ModelInfo{ID: "tiny"}); err != nil {
		t.Fatal(err)
	}

	select {
	case <-service.started:
	case <-time.After(time.Second):
		t.Fatal("Transcribe() did not start service in background")
	}

	app.shutdown(context.Background())

	if service.wasClosedBeforeDone() {
		t.Fatal("shutdown() closed service before transcription job observed cancellation")
	}
	select {
	case <-service.closed:
	default:
		t.Fatal("shutdown() did not close transcription service")
	}
}

func TestAppWaitForJobsReturnsTrueAfterJobDone(t *testing.T) {
	app := NewApp("")
	release := make(chan struct{})

	app.jobs.Add(1)
	go func() {
		defer app.jobs.Done()
		<-release
	}()

	close(release)
	if !app.waitForJobs(time.Second) {
		t.Fatal("waitForJobs() = false, want true after job completes")
	}
}
