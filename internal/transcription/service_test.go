package transcription

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/engine"
	"H13Transcriber/internal/session"
)

type fakeDecoder struct {
	input audio.PCMInput
	err   error
	paths []string
}

func (decoder *fakeDecoder) Decode(path string) (audio.PCMInput, error) {
	decoder.paths = append(decoder.paths, path)
	if decoder.err != nil {
		return audio.PCMInput{}, decoder.err
	}
	return decoder.input, nil
}

type fixedDecoder struct {
	input audio.PCMInput
}

func (decoder fixedDecoder) Decode(path string) (audio.PCMInput, error) {
	return decoder.input, nil
}

type recordingEngine struct {
	loadErr         error
	transcribeErr   error
	closeErr        error
	segments        []domain.TranscriptSegment
	loadCalls       int
	transcribeCalls int
	closeCalls      int
	model           domain.ModelInfo
	input           audio.PCMInput
	options         engine.TranscriptionOptions
}

func (recorder *recordingEngine) ID() string {
	return "recording"
}

func (recorder *recordingEngine) LoadModel(ctx context.Context, model domain.ModelInfo) error {
	recorder.loadCalls++
	recorder.model = model
	return recorder.loadErr
}

func (recorder *recordingEngine) Transcribe(ctx context.Context, input audio.PCMInput, options engine.TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	recorder.transcribeCalls++
	recorder.input = input
	recorder.options = options
	if recorder.transcribeErr != nil {
		return nil, recorder.transcribeErr
	}
	if progress != nil {
		progress(domain.ProgressEvent{Kind: "transcription", Progress: 1})
	}
	return recorder.segments, nil
}

func (recorder *recordingEngine) Close() error {
	recorder.closeCalls++
	return recorder.closeErr
}

type interleavingEngine struct {
	mu           sync.Mutex
	loadedModel  string
	firstLoaded  chan struct{}
	secondLoaded chan struct{}
	errs         chan error
}

func newInterleavingEngine() *interleavingEngine {
	return &interleavingEngine{
		firstLoaded:  make(chan struct{}),
		secondLoaded: make(chan struct{}),
		errs:         make(chan error, 2),
	}
}

func (checker *interleavingEngine) ID() string {
	return "interleaving"
}

func (checker *interleavingEngine) LoadModel(ctx context.Context, model domain.ModelInfo) error {
	checker.mu.Lock()
	checker.loadedModel = model.ID
	checker.mu.Unlock()

	switch model.ID {
	case "model-a":
		close(checker.firstLoaded)
		select {
		case <-checker.secondLoaded:
		case <-time.After(100 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
		}
	case "model-b":
		close(checker.secondLoaded)
	}
	return nil
}

func (checker *interleavingEngine) Transcribe(ctx context.Context, input audio.PCMInput, options engine.TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	checker.mu.Lock()
	loaded := checker.loadedModel
	checker.mu.Unlock()

	if loaded != options.InitialPrompt {
		err := errors.New("transcribe saw loaded model " + loaded + ", want " + options.InitialPrompt)
		checker.errs <- err
		return nil, err
	}
	return []domain.TranscriptSegment{{ID: "segment-001", Text: options.InitialPrompt}}, nil
}

func (checker *interleavingEngine) Close() error {
	return nil
}

type blockingEngine struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
}

func newBlockingEngine() *blockingEngine {
	return &blockingEngine{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
}

func (blocker *blockingEngine) ID() string {
	return "blocking"
}

func (blocker *blockingEngine) LoadModel(ctx context.Context, model domain.ModelInfo) error {
	return nil
}

func (blocker *blockingEngine) Transcribe(ctx context.Context, input audio.PCMInput, options engine.TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	blocker.once.Do(func() {
		close(blocker.started)
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-blocker.release:
		return []domain.TranscriptSegment{{ID: "segment-001", Text: "done"}}, nil
	}
}

func (blocker *blockingEngine) Close() error {
	close(blocker.release)
	return nil
}

func TestServiceTranscribeCreatesAndSavesSession(t *testing.T) {
	dir := t.TempDir()
	decoder := &fakeDecoder{input: audio.PCMInput{Samples: []float32{0.1, 0.2}, SampleRate: 16000, DurationMS: 2000}}
	segments := []domain.TranscriptSegment{
		{ID: "segment-001", StartMS: 0, EndMS: 1000, Text: "hello"},
		{ID: "segment-002", StartMS: 1000, EndMS: 2000, Text: "world"},
	}
	service := NewService(decoder, engine.NewFakeEngine(segments), session.NewStore(dir))
	request := Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
		Options: engine.TranscriptionOptions{
			Language: "en",
		},
	}

	var events []domain.ProgressEvent
	got, err := service.Transcribe(context.Background(), request, func(event domain.ProgressEvent) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("Transcribe() error = %v", err)
	}

	if got.ID == "" {
		t.Fatal("session ID is empty")
	}
	if got.SourcePath != request.Source.Path || got.SourceName != request.Source.Name {
		t.Fatalf("source = (%q, %q), want (%q, %q)", got.SourcePath, got.SourceName, request.Source.Path, request.Source.Name)
	}
	if got.ModelID != request.Model.ID || got.ModelName != request.Model.Name {
		t.Fatalf("model = (%q, %q), want (%q, %q)", got.ModelID, got.ModelName, request.Model.ID, request.Model.Name)
	}
	if got.EngineID != "fake" {
		t.Fatalf("EngineID = %q, want fake", got.EngineID)
	}
	if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
		t.Fatalf("timestamps must be set: CreatedAt=%s UpdatedAt=%s", got.CreatedAt, got.UpdatedAt)
	}
	if got.UpdatedAt.Before(got.CreatedAt) {
		t.Fatalf("UpdatedAt %s before CreatedAt %s", got.UpdatedAt, got.CreatedAt)
	}
	if len(decoder.paths) != 1 || decoder.paths[0] != request.Source.Path {
		t.Fatalf("decoder paths = %v, want [%q]", decoder.paths, request.Source.Path)
	}
	if len(events) == 0 {
		t.Fatal("progress callback was not called")
	}
	if len(got.Original) != len(segments) || len(got.Edited) != len(segments) {
		t.Fatalf("segments = original:%d edited:%d, want %d", len(got.Original), len(got.Edited), len(segments))
	}

	loaded, err := session.NewStore(dir).Load(got.ID)
	if err != nil {
		t.Fatalf("Load(saved session) error = %v", err)
	}
	if loaded.ID != got.ID {
		t.Fatalf("loaded ID = %q, want %q", loaded.ID, got.ID)
	}
}

func TestServiceTranscribeSerializesEngineUseAcrossConcurrentRequests(t *testing.T) {
	checker := newInterleavingEngine()
	service := NewService(
		fixedDecoder{input: audio.PCMInput{Samples: []float32{0.1}, SampleRate: 16000, DurationMS: 100}},
		checker,
		session.NewStore(t.TempDir()),
	)

	ctx := context.Background()
	requestA := Request{
		Source:  domain.AudioSource{Path: "/audio/a.wav", Name: "a.wav"},
		Model:   domain.ModelInfo{ID: "model-a", Name: "Model A"},
		Options: engine.TranscriptionOptions{InitialPrompt: "model-a"},
	}
	requestB := Request{
		Source:  domain.AudioSource{Path: "/audio/b.wav", Name: "b.wav"},
		Model:   domain.ModelInfo{ID: "model-b", Name: "Model B"},
		Options: engine.TranscriptionOptions{InitialPrompt: "model-b"},
	}

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := service.Transcribe(ctx, requestA, nil)
		errs <- err
	}()

	select {
	case <-checker.firstLoaded:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for first LoadModel")
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := service.Transcribe(ctx, requestB, nil)
		errs <- err
	}()
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("Transcribe() error = %v", err)
		}
	}
	select {
	case err := <-checker.errs:
		t.Fatalf("engine interleaving detected: %v", err)
	default:
	}
}

func TestServiceTranscribeReturnsContextErrorWhileWaitingForEngineSlot(t *testing.T) {
	blocker := newBlockingEngine()
	service := NewService(
		fixedDecoder{input: audio.PCMInput{Samples: []float32{0.1}, SampleRate: 16000, DurationMS: 100}},
		blocker,
		session.NewStore(t.TempDir()),
	)
	firstCtx, cancelFirst := context.WithCancel(context.Background())
	defer cancelFirst()

	firstDone := make(chan error, 1)
	go func() {
		_, err := service.Transcribe(firstCtx, Request{
			Source: domain.AudioSource{Path: "/audio/a.wav", Name: "a.wav"},
			Model:  domain.ModelInfo{ID: "model-a", Name: "Model A"},
		}, nil)
		firstDone <- err
	}()

	select {
	case <-blocker.started:
	case <-time.After(time.Second):
		t.Fatal("first Transcribe() did not enter engine")
	}

	secondCtx, cancelSecond := context.WithCancel(context.Background())
	cancelSecond()

	started := time.Now()
	secondDone := make(chan error, 1)
	go func() {
		_, err := service.Transcribe(secondCtx, Request{
			Source: domain.AudioSource{Path: "/audio/b.wav", Name: "b.wav"},
			Model:  domain.ModelInfo{ID: "model-b", Name: "Model B"},
		}, nil)
		secondDone <- err
	}()

	var err error
	select {
	case err = <-secondDone:
	case <-time.After(100 * time.Millisecond):
		cancelFirst()
		<-firstDone
		t.Fatal("second Transcribe() did not return promptly after context cancellation while waiting for engine slot")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("second Transcribe() error = %v, want %v", err, context.Canceled)
	}
	if elapsed := time.Since(started); elapsed > 100*time.Millisecond {
		t.Fatalf("second Transcribe() waited %s for engine slot after context cancellation", elapsed)
	}

	cancelFirst()
	select {
	case err := <-firstDone:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("first Transcribe() error = %v, want %v", err, context.Canceled)
		}
	case <-time.After(time.Second):
		t.Fatal("first Transcribe() did not finish after cancellation")
	}
}

func TestServiceCloseReturnsContextErrorWhileWaitingForEngineSlot(t *testing.T) {
	blocker := newBlockingEngine()
	service := NewService(
		fixedDecoder{input: audio.PCMInput{Samples: []float32{0.1}, SampleRate: 16000, DurationMS: 100}},
		blocker,
		session.NewStore(t.TempDir()),
	)

	firstDone := make(chan error, 1)
	go func() {
		_, err := service.Transcribe(context.Background(), Request{
			Source: domain.AudioSource{Path: "/audio/a.wav", Name: "a.wav"},
			Model:  domain.ModelInfo{ID: "model-a", Name: "Model A"},
		}, nil)
		firstDone <- err
	}()

	select {
	case <-blocker.started:
	case <-time.After(time.Second):
		t.Fatal("Transcribe() did not enter engine")
	}

	closeCtx, cancelClose := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelClose()

	started := time.Now()
	err := service.Close(closeCtx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Close() error = %v, want %v", err, context.DeadlineExceeded)
	}
	if elapsed := time.Since(started); elapsed > 200*time.Millisecond {
		t.Fatalf("Close() waited %s after context deadline while engine slot was held", elapsed)
	}

	close(blocker.release)
	select {
	case err := <-firstDone:
		if err != nil {
			t.Fatalf("Transcribe() error after releasing blocker = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Transcribe() did not finish after releasing blocker")
	}
}

func TestServiceTranscribeReturnsIndependentOriginalAndEditedSlices(t *testing.T) {
	service := NewService(
		&fakeDecoder{},
		engine.NewFakeEngine([]domain.TranscriptSegment{{ID: "segment-001", Text: "original"}}),
		session.NewStore(t.TempDir()),
	)

	got, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if err != nil {
		t.Fatalf("Transcribe() error = %v", err)
	}

	got.Edited[0].Text = "edited"
	if got.Original[0].Text != "original" {
		t.Fatalf("mutating Edited changed Original to %q", got.Original[0].Text)
	}

	got.Original[0].Text = "changed original"
	if got.Edited[0].Text != "edited" {
		t.Fatalf("mutating Original changed Edited to %q", got.Edited[0].Text)
	}
}

func TestServiceTranscribePropagatesDecoderError(t *testing.T) {
	wantErr := errors.New("decode failed")
	engine := &recordingEngine{}
	service := NewService(&fakeDecoder{err: wantErr}, engine, session.NewStore(t.TempDir()))

	_, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/broken.wav", Name: "broken.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Transcribe() error = %v, want %v", err, wantErr)
	}
	if engine.loadCalls != 0 {
		t.Fatalf("LoadModel() calls = %d, want 0", engine.loadCalls)
	}
	if engine.transcribeCalls != 0 {
		t.Fatalf("Transcribe() calls = %d, want 0", engine.transcribeCalls)
	}
}

func TestServiceTranscribePropagatesStoreError(t *testing.T) {
	blockingFile := filepath.Join(t.TempDir(), "sessions")
	if err := os.WriteFile(blockingFile, []byte("not a directory"), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	service := NewService(&fakeDecoder{}, engine.NewFakeEngine(nil), session.NewStore(blockingFile))

	_, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if err == nil {
		t.Fatal("Transcribe() error = nil, want store error")
	}
}

func TestServiceTranscribePropagatesLoadErrorWithoutSavingSession(t *testing.T) {
	dir := t.TempDir()
	wantErr := errors.New("load failed")
	engine := &recordingEngine{loadErr: wantErr}
	service := NewService(&fakeDecoder{}, engine, session.NewStore(dir))

	_, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Transcribe() error = %v, want %v", err, wantErr)
	}
	if engine.loadCalls != 1 {
		t.Fatalf("LoadModel() calls = %d, want 1", engine.loadCalls)
	}
	if engine.transcribeCalls != 0 {
		t.Fatalf("Transcribe() calls = %d, want 0", engine.transcribeCalls)
	}
	assertSessionDirEmpty(t, dir)
}

func TestServiceTranscribePropagatesTranscribeErrorWithoutSavingSession(t *testing.T) {
	dir := t.TempDir()
	wantErr := errors.New("transcribe failed")
	engine := &recordingEngine{transcribeErr: wantErr}
	service := NewService(&fakeDecoder{}, engine, session.NewStore(dir))

	_, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base"},
	}, nil)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Transcribe() error = %v, want %v", err, wantErr)
	}
	if engine.loadCalls != 1 {
		t.Fatalf("LoadModel() calls = %d, want 1", engine.loadCalls)
	}
	if engine.transcribeCalls != 1 {
		t.Fatalf("Transcribe() calls = %d, want 1", engine.transcribeCalls)
	}
	assertSessionDirEmpty(t, dir)
}

func TestServiceTranscribeForwardsModelInputAndOptions(t *testing.T) {
	dir := t.TempDir()
	input := audio.PCMInput{Samples: []float32{0.1, 0.2}, SampleRate: 16000, DurationMS: 2000}
	recorder := &recordingEngine{
		segments: []domain.TranscriptSegment{{ID: "segment-001", Text: "hello"}},
	}
	service := NewService(&fakeDecoder{input: input}, recorder, session.NewStore(dir))
	request := Request{
		Source: domain.AudioSource{Path: "/audio/meeting.wav", Name: "meeting.wav"},
		Model:  domain.ModelInfo{ID: "base", Name: "Base", Path: "/models/base.bin"},
		Options: engine.TranscriptionOptions{
			Language:           "ru",
			TranslateToEnglish: true,
			UseBeamSearch:      true,
			BeamSize:           8,
			InitialPrompt:      "context",
		},
	}

	got, err := service.Transcribe(context.Background(), request, nil)
	if err != nil {
		t.Fatalf("Transcribe() error = %v", err)
	}
	if got.EngineID != "recording" {
		t.Fatalf("EngineID = %q, want recording", got.EngineID)
	}
	if !reflect.DeepEqual(recorder.model, request.Model) {
		t.Fatalf("LoadModel() model = %#v, want %#v", recorder.model, request.Model)
	}
	if !reflect.DeepEqual(recorder.input, input) {
		t.Fatalf("Transcribe() input = %#v, want %#v", recorder.input, input)
	}
	if !reflect.DeepEqual(recorder.options, request.Options) {
		t.Fatalf("Transcribe() options = %#v, want %#v", recorder.options, request.Options)
	}
}

func TestServiceCloseClosesEngine(t *testing.T) {
	wantErr := errors.New("close failed")
	recorder := &recordingEngine{closeErr: wantErr}
	service := NewService(&fakeDecoder{}, recorder, session.NewStore(t.TempDir()))

	err := service.Close(context.Background())
	if !errors.Is(err, wantErr) {
		t.Fatalf("Close() error = %v, want %v", err, wantErr)
	}
	if recorder.closeCalls != 1 {
		t.Fatalf("Close() calls = %d, want 1", recorder.closeCalls)
	}
}

func assertSessionDirEmpty(t *testing.T, dir string) {
	t.Helper()

	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("session dir entries = %v, want empty", entries)
	}
}
