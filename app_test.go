package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/models"
	"H13Transcriber/internal/session"
	"H13Transcriber/internal/transcription"

	"github.com/wailsapp/wails/v2/pkg/runtime"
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
	if !strings.Contains(err.Error(), "MP3 or WAV") {
		t.Fatalf("unsupported file error should name the supported formats, got %q", err)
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

func TestAppSaveTranscriptPersistsEditedSession(t *testing.T) {
	dir := t.TempDir()
	app := NewApp("")
	app.sessionStore = session.NewStore(dir)
	transcript := testTranscriptSession()
	transcript.Edited[0].Text = "Edited transcript text."

	if err := app.SaveTranscript(transcript); err != nil {
		t.Fatal(err)
	}

	loaded, err := session.NewStore(dir).Load(transcript.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.Edited[0].Text; got != "Edited transcript text." {
		t.Fatalf("saved edited text = %q, want edited transcript", got)
	}
}

func TestAppExportMarkdownSavesTranscriptBeforeWritingEditedMarkdown(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "interview.md")
	app := NewApp("")
	app.ctx = context.Background()
	app.sessionStore = session.NewStore(dir)
	app.now = func() time.Time {
		return time.Date(2026, 5, 16, 10, 30, 0, 0, time.UTC)
	}
	app.saveFileDialog = func(ctx context.Context, options runtime.SaveDialogOptions) (string, error) {
		if ctx != app.ctx {
			t.Fatalf("save dialog context = %v, want app context", ctx)
		}
		if options.Title != "Export transcript as Markdown" {
			t.Fatalf("unexpected export dialog title %q", options.Title)
		}
		if options.DefaultFilename != "interview.md" {
			t.Fatalf("default filename = %q, want interview.md", options.DefaultFilename)
		}
		if len(options.Filters) != 1 || options.Filters[0].Pattern != "*.md" {
			t.Fatalf("filters = %#v, want markdown filter", options.Filters)
		}
		loaded, err := session.NewStore(dir).Load("session-1")
		if err != nil {
			t.Fatalf("transcript was not saved before dialog: %v", err)
		}
		if got := loaded.Edited[0].Text; got != "Edited export text." {
			t.Fatalf("saved edited text before dialog = %q, want edited export text", got)
		}
		return target, nil
	}
	transcript := testTranscriptSession()
	transcript.Original[0].Text = "Original text that should not be exported."
	transcript.Edited[0].Text = "Edited export text."

	got, err := app.ExportMarkdown(transcript)
	if err != nil {
		t.Fatal(err)
	}
	if got != target {
		t.Fatalf("ExportMarkdown() path = %q, want %q", got, target)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	markdown := string(data)
	if !strings.Contains(markdown, "Edited export text.") {
		t.Fatalf("exported markdown missing edited text:\n%s", markdown)
	}
	if strings.Contains(markdown, "Original text that should not be exported.") {
		t.Fatalf("exported markdown used original text:\n%s", markdown)
	}
}

func TestAppExportMarkdownCancelReturnsEmptyPathAndDoesNotWrite(t *testing.T) {
	dir := t.TempDir()
	app := NewApp("")
	app.ctx = context.Background()
	app.sessionStore = session.NewStore(dir)
	app.saveFileDialog = func(context.Context, runtime.SaveDialogOptions) (string, error) {
		return "", nil
	}
	transcript := testTranscriptSession()

	got, err := app.ExportMarkdown(transcript)
	if err != nil {
		t.Fatal(err)
	}
	if got != "" {
		t.Fatalf("ExportMarkdown() path = %q, want empty path on cancel", got)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "session-1.json" {
		t.Fatalf("session dir entries after cancel = %#v, want only saved session JSON", entries)
	}
}

func TestAppExportMarkdownReturnsDialogErrorWithoutWritingFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "should-not-exist.md")
	wantErr := errors.New("dialog failed")
	app := NewApp("")
	app.ctx = context.Background()
	app.sessionStore = session.NewStore(dir)
	app.saveFileDialog = func(context.Context, runtime.SaveDialogOptions) (string, error) {
		return target, wantErr
	}

	got, err := app.ExportMarkdown(testTranscriptSession())
	if !errors.Is(err, wantErr) {
		t.Fatalf("ExportMarkdown() error = %v, want %v", err, wantErr)
	}
	if got != "" {
		t.Fatalf("ExportMarkdown() path = %q, want empty path on dialog error", got)
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("target file exists after dialog error: %v", err)
	}
}

func TestDefaultMarkdownFilenameUsesBaseNameFromSourceName(t *testing.T) {
	transcript := testTranscriptSession()
	transcript.SourceName = "../nested/interview.wav"
	transcript.SourcePath = "/fallback/ignored.mp3"

	if got := defaultMarkdownFilename(transcript); got != "interview.md" {
		t.Fatalf("defaultMarkdownFilename() = %q, want interview.md", got)
	}
}

func testTranscriptSession() domain.TranscriptSession {
	return domain.TranscriptSession{
		ID:         "session-1",
		SourcePath: "/audio/interview.wav",
		SourceName: "interview.wav",
		CreatedAt:  time.Date(2026, 5, 16, 8, 20, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2026, 5, 16, 9, 0, 0, 0, time.UTC),
		ModelID:    "tiny",
		ModelName:  "Tiny",
		EngineID:   "whisper.cpp",
		Original: []domain.TranscriptSegment{
			{ID: "segment-1", StartMS: 0, EndMS: 1200, Text: "Original transcript text."},
		},
		Edited: []domain.TranscriptSegment{
			{ID: "segment-1", StartMS: 0, EndMS: 1200, Text: "Edited transcript text."},
		},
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

func (service *blockingTranscriptionService) Close(context.Context) error {
	close(service.release)
	return nil
}

type recordingTranscriptionService struct {
	requests chan transcription.Request
}

func newRecordingTranscriptionService() *recordingTranscriptionService {
	return &recordingTranscriptionService{requests: make(chan transcription.Request, 1)}
}

func (service *recordingTranscriptionService) Transcribe(_ context.Context, request transcription.Request, _ func(domain.ProgressEvent)) (domain.TranscriptSession, error) {
	service.requests <- request
	return domain.TranscriptSession{ID: "session-001"}, nil
}

func (service *recordingTranscriptionService) Close(context.Context) error {
	return nil
}

func TestAppTranscribeForwardsLanguageOptionToService(t *testing.T) {
	service := newRecordingTranscriptionService()
	app := NewApp("")
	app.ctx = context.Background()
	app.service = service
	app.emitEvent = func(context.Context, string, ...interface{}) {}

	source := domain.AudioSource{Path: "sample.wav", Name: "sample.wav"}
	model := domain.ModelInfo{ID: "tiny", Name: "Tiny"}
	if _, err := app.Transcribe(source, model, TranscribeOptions{Language: "ru"}); err != nil {
		t.Fatal(err)
	}

	select {
	case request := <-service.requests:
		if request.Source != source {
			t.Fatalf("request.Source = %#v, want %#v", request.Source, source)
		}
		if request.Model != model {
			t.Fatalf("request.Model = %#v, want %#v", request.Model, model)
		}
		if request.Options.Language != "ru" {
			t.Fatalf("request.Options.Language = %q, want ru", request.Options.Language)
		}
	case <-time.After(time.Second):
		t.Fatal("Transcribe() did not call service")
	}
}

func TestAppTranscribeReturnsJobImmediatelyAndJobCanBeCanceled(t *testing.T) {
	service := newBlockingTranscriptionService()
	app := NewApp("")
	app.ctx = context.Background()
	app.service = service
	app.emitEvent = func(context.Context, string, ...interface{}) {}

	job, err := app.Transcribe(domain.AudioSource{Path: "sample.wav"}, domain.ModelInfo{ID: "tiny"}, TranscribeOptions{})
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

func (service *shutdownAwareTranscriptionService) Close(context.Context) error {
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

	if _, err := app.Transcribe(domain.AudioSource{Path: "sample.wav"}, domain.ModelInfo{ID: "tiny"}, TranscribeOptions{}); err != nil {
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

type cancellationIgnoringTranscriptionService struct {
	started chan context.Context
	release chan struct{}
}

func newCancellationIgnoringTranscriptionService() *cancellationIgnoringTranscriptionService {
	return &cancellationIgnoringTranscriptionService{
		started: make(chan context.Context, 1),
		release: make(chan struct{}),
	}
}

func (service *cancellationIgnoringTranscriptionService) Transcribe(ctx context.Context, _ transcription.Request, _ func(domain.ProgressEvent)) (domain.TranscriptSession, error) {
	service.started <- ctx
	<-service.release
	return domain.TranscriptSession{ID: "session-001"}, nil
}

func (service *cancellationIgnoringTranscriptionService) Close(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

func TestAppShutdownDoesNotBlockForeverWhenJobIgnoresCancellationAndServiceCloseTimesOut(t *testing.T) {
	service := newCancellationIgnoringTranscriptionService()
	app := NewApp("")
	app.ctx = context.Background()
	app.service = service
	app.emitEvent = func(context.Context, string, ...interface{}) {}
	app.jobWaitTimeout = 20 * time.Millisecond
	app.serviceCloseTimeout = 20 * time.Millisecond

	if _, err := app.Transcribe(domain.AudioSource{Path: "sample.wav"}, domain.ModelInfo{ID: "tiny"}, TranscribeOptions{}); err != nil {
		t.Fatal(err)
	}

	select {
	case <-service.started:
	case <-time.After(time.Second):
		t.Fatal("Transcribe() did not start service in background")
	}

	started := time.Now()
	app.shutdown(context.Background())
	if elapsed := time.Since(started); elapsed > 250*time.Millisecond {
		t.Fatalf("shutdown() took %s, want bounded shutdown despite stuck job and service close", elapsed)
	}

	close(service.release)
	if !app.waitForJobs(time.Second) {
		t.Fatal("transcription job did not finish after release")
	}
}

type startRecordingTranscriptionService struct {
	started chan struct{}
}

func newStartRecordingTranscriptionService() *startRecordingTranscriptionService {
	return &startRecordingTranscriptionService{started: make(chan struct{}, 1)}
}

func (service *startRecordingTranscriptionService) Transcribe(context.Context, transcription.Request, func(domain.ProgressEvent)) (domain.TranscriptSession, error) {
	service.started <- struct{}{}
	return domain.TranscriptSession{ID: "session-001"}, nil
}

func (service *startRecordingTranscriptionService) Close(context.Context) error {
	return nil
}

func TestAppTranscribeReturnsErrorAfterShutdownBeginsAndDoesNotStartJob(t *testing.T) {
	service := newStartRecordingTranscriptionService()
	app := NewApp("")
	app.ctx = context.Background()
	app.service = service
	app.emitEvent = func(context.Context, string, ...interface{}) {}
	app.jobWaitTimeout = time.Millisecond
	app.serviceCloseTimeout = time.Millisecond

	app.shutdown(context.Background())

	job, err := app.Transcribe(domain.AudioSource{Path: "sample.wav"}, domain.ModelInfo{ID: "tiny"}, TranscribeOptions{})
	if err == nil {
		t.Fatal("Transcribe() error = nil, want shutdown rejection")
	}
	if job.ID != "" {
		t.Fatalf("Transcribe() job ID = %q, want empty job on shutdown rejection", job.ID)
	}
	select {
	case <-service.started:
		t.Fatal("Transcribe() started background work after shutdown began")
	default:
	}
	if !app.waitForJobs(50 * time.Millisecond) {
		t.Fatal("Transcribe() after shutdown added a background job")
	}
}

func TestAppDownloadModelReturnsErrorAfterShutdownBeginsAndDoesNotStartJob(t *testing.T) {
	requested := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requested <- struct{}{}
		_, _ = w.Write([]byte("model"))
	}))
	defer server.Close()

	app := NewApp("")
	app.ctx = context.Background()
	app.modelManager = models.NewManager(t.TempDir(), []domain.ModelInfo{{
		ID:       "tiny",
		Name:     "Tiny",
		FileName: "tiny.bin",
		URL:      server.URL,
	}})
	app.jobWaitTimeout = time.Millisecond
	app.serviceCloseTimeout = time.Millisecond

	app.shutdown(context.Background())

	err := app.DownloadModel("tiny")
	if err == nil {
		t.Fatal("DownloadModel() error = nil, want shutdown rejection")
	}
	select {
	case <-requested:
		t.Fatal("DownloadModel() started background download after shutdown began")
	case <-time.After(50 * time.Millisecond):
	}
	if !app.waitForJobs(50 * time.Millisecond) {
		t.Fatal("DownloadModel() after shutdown added a background job")
	}
}

func TestAppDownloadModelUsesInjectedEmitter(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tiny.bin"), []byte("already downloaded"), 0o644); err != nil {
		t.Fatal(err)
	}

	events := make(chan string, 1)
	app := NewApp("")
	app.ctx = context.Background()
	app.modelManager = models.NewManager(dir, []domain.ModelInfo{{
		ID:       "tiny",
		Name:     "Tiny",
		FileName: "tiny.bin",
		URL:      "http://example.invalid/tiny.bin",
	}})
	app.emitEvent = func(_ context.Context, eventName string, _ ...interface{}) {
		events <- eventName
	}

	if err := app.DownloadModel("tiny"); err != nil {
		t.Fatal(err)
	}
	if !app.waitForJobs(time.Second) {
		t.Fatal("DownloadModel() did not finish")
	}

	select {
	case eventName := <-events:
		if eventName != "model-download-progress" {
			t.Fatalf("emitted event = %q, want model-download-progress", eventName)
		}
	default:
		t.Fatal("DownloadModel() did not use injected emitter")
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
