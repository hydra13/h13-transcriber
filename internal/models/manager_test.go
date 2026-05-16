package models

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"H13Transcriber/internal/domain"
)

func TestManagerMarksDownloadedModels(t *testing.T) {
	dir := t.TempDir()
	model := domain.ModelInfo{
		ID:       "small",
		Name:     "Small",
		FileName: "ggml-small.bin",
	}
	target := filepath.Join(dir, model.FileName)
	if err := os.WriteFile(target, []byte("model"), 0o644); err != nil {
		t.Fatalf("write model fixture: %v", err)
	}

	manager := NewManager(dir, []domain.ModelInfo{model})
	models, err := manager.ListModels()
	if err != nil {
		t.Fatalf("list models: %v", err)
	}

	if len(models) != 1 {
		t.Fatalf("expected 1 model, got %d", len(models))
	}
	if !models[0].Downloaded {
		t.Fatalf("expected model to be marked downloaded: %#v", models[0])
	}
	if models[0].Path != target {
		t.Fatalf("expected path %q, got %q", target, models[0].Path)
	}
}

func TestDownloadModelWritesAtomicallyAndReportsFinalProgress(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("fake-model-data")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "15")
		if _, err := w.Write(payload); err != nil {
			t.Fatalf("write response: %v", err)
		}
	}))
	defer server.Close()

	model := domain.ModelInfo{
		ID:       "small",
		Name:     "Small",
		FileName: "ggml-small.bin",
		URL:      server.URL,
	}
	manager := NewManager(dir, []domain.ModelInfo{model})

	var events []domain.ProgressEvent
	err := manager.Download(context.Background(), "small", func(event domain.ProgressEvent) {
		events = append(events, event)
	})
	if err != nil {
		t.Fatalf("download model: %v", err)
	}

	got, err := os.ReadFile(filepath.Join(dir, model.FileName))
	if err != nil {
		t.Fatalf("read target model: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("expected payload %q, got %q", payload, got)
	}
	if _, err := os.Stat(filepath.Join(dir, model.FileName+".tmp")); !os.IsNotExist(err) {
		t.Fatalf("expected temp file to be removed, stat err: %v", err)
	}
	if len(events) == 0 {
		t.Fatal("expected progress events")
	}
	last := events[len(events)-1]
	if last.JobID != model.ID || last.Kind != "model-download" || last.Progress != 1 {
		t.Fatalf("expected final progress event for completed download, got %#v", last)
	}
}

func TestDownloadRejectsDuplicateInFlight(t *testing.T) {
	dir := t.TempDir()
	requestStarted := make(chan struct{}, 2)
	releaseRequest := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestStarted <- struct{}{}
		<-releaseRequest
		if _, err := w.Write([]byte("fake-model-data")); err != nil {
			t.Logf("write response: %v", err)
		}
	}))
	defer server.Close()

	model := domain.ModelInfo{
		ID:       "small",
		Name:     "Small",
		FileName: "ggml-small.bin",
		URL:      server.URL,
	}
	manager := NewManager(dir, []domain.ModelInfo{model})

	firstDone := make(chan error, 1)
	go func() {
		firstDone <- manager.Download(context.Background(), "small", nil)
	}()
	waitForSignal(t, requestStarted, "first request to start")

	secondDone := make(chan error, 1)
	go func() {
		secondDone <- manager.Download(context.Background(), "small", nil)
	}()

	var secondErr error
	select {
	case secondErr = <-secondDone:
	case <-time.After(250 * time.Millisecond):
		close(releaseRequest)
		<-firstDone
		select {
		case <-secondDone:
		case <-time.After(time.Second):
		}
		t.Fatal("expected duplicate download to be rejected promptly")
	}
	if secondErr == nil || !strings.Contains(secondErr.Error(), `model "small" download already in progress`) {
		close(releaseRequest)
		<-firstDone
		t.Fatalf("expected already in progress error, got %v", secondErr)
	}

	close(releaseRequest)
	if err := waitForResult(t, firstDone, "first download to finish"); err != nil {
		t.Fatalf("first download: %v", err)
	}
}

func TestDownloadRejectsDuplicateWhenTargetAppearsWhileInFlight(t *testing.T) {
	dir := t.TempDir()
	requestStarted := make(chan struct{})
	releaseRequest := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(requestStarted)
		<-releaseRequest
		if _, err := w.Write([]byte("downloaded-model")); err != nil {
			t.Logf("write response: %v", err)
		}
	}))
	defer server.Close()

	model := domain.ModelInfo{
		ID:       "small",
		Name:     "Small",
		FileName: "ggml-small.bin",
		URL:      server.URL,
	}
	manager := NewManager(dir, []domain.ModelInfo{model})

	firstDone := make(chan error, 1)
	go func() {
		firstDone <- manager.Download(context.Background(), "small", nil)
	}()
	waitForSignal(t, requestStarted, "first request to start")

	// This guards the TOCTOU ordering: once a model is reserved as in-flight,
	// duplicate callers must not make their decision from the target file state.
	target := filepath.Join(dir, model.FileName)
	if err := os.WriteFile(target, []byte("appeared"), 0o644); err != nil {
		close(releaseRequest)
		<-firstDone
		t.Fatalf("write appeared target: %v", err)
	}

	secondErr := manager.Download(context.Background(), "small", nil)
	if secondErr == nil || !strings.Contains(secondErr.Error(), `model "small" download already in progress`) {
		close(releaseRequest)
		<-firstDone
		t.Fatalf("expected already in progress error, got %v", secondErr)
	}

	close(releaseRequest)
	if err := waitForResult(t, firstDone, "first download to finish"); err != nil {
		t.Fatalf("first download: %v", err)
	}
}

func TestCancelDownloadStopsRequestAndRemovesFiles(t *testing.T) {
	dir := t.TempDir()
	requestStarted := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		flusher, ok := w.(http.Flusher)
		if !ok {
			t.Fatal("expected response writer to flush")
		}

		w.Header().Set("Content-Length", "100")
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("partial")); err != nil {
			t.Logf("write partial response: %v", err)
			return
		}
		flusher.Flush()
		close(requestStarted)
		<-r.Context().Done()
	}))
	defer server.Close()

	model := domain.ModelInfo{
		ID:       "small",
		Name:     "Small",
		FileName: "ggml-small.bin",
		URL:      server.URL,
	}
	manager := NewManager(dir, []domain.ModelInfo{model})

	done := make(chan error, 1)
	go func() {
		done <- manager.Download(context.Background(), "small", nil)
	}()

	waitForSignal(t, requestStarted, "download request to start")
	manager.Cancel("small")

	if err := waitForResult(t, done, "download cancellation"); err == nil {
		t.Fatal("expected canceled download to return an error")
	}
	if _, err := os.Stat(filepath.Join(dir, model.FileName)); !os.IsNotExist(err) {
		t.Fatalf("expected final file to be absent, stat err: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, model.FileName+".tmp")); !os.IsNotExist(err) {
		t.Fatalf("expected temp file to be removed, stat err: %v", err)
	}
}

func waitForSignal(t *testing.T, ch <-chan struct{}, name string) {
	t.Helper()

	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for %s", name)
	}
}

func waitForResult(t *testing.T, ch <-chan error, name string) error {
	t.Helper()

	select {
	case err := <-ch:
		return err
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for %s", name)
		return nil
	}
}
