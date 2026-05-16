package models

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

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
