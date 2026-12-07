package models

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"H13Transcriber/internal/domain"
)

type Manager struct {
	dir     string
	catalog []domain.ModelInfo

	mu       sync.Mutex
	cancel   map[string]context.CancelFunc
	inFlight map[string]struct{}
}

func NewManager(dir string, catalog []domain.ModelInfo) *Manager {
	catalogCopy := make([]domain.ModelInfo, len(catalog))
	copy(catalogCopy, catalog)

	return &Manager{
		dir:      dir,
		catalog:  catalogCopy,
		cancel:   make(map[string]context.CancelFunc),
		inFlight: make(map[string]struct{}),
	}
}

func (m *Manager) ListModels() ([]domain.ModelInfo, error) {
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return nil, fmt.Errorf("could not create the models folder: %w", err)
	}

	result := make([]domain.ModelInfo, 0, len(m.catalog))
	for _, model := range m.catalog {
		model.Path = filepath.Join(m.dir, model.FileName)
		if _, err := os.Stat(model.Path); err == nil {
			model.Downloaded = true
		} else if !os.IsNotExist(err) {
			return nil, fmt.Errorf("could not check the file for model %q: %w", model.ID, err)
		}
		result = append(result, model)
	}

	return result, nil
}

func (m *Manager) Download(ctx context.Context, modelID string, progress func(domain.ProgressEvent)) error {
	model, ok := m.find(modelID)
	if !ok {
		return fmt.Errorf("model %q is missing from the catalog", modelID)
	}

	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return fmt.Errorf("could not create the models folder: %w", err)
	}

	downloadCtx, cancel := context.WithCancel(ctx)
	m.mu.Lock()
	if _, exists := m.inFlight[modelID]; exists {
		m.mu.Unlock()
		cancel()
		return fmt.Errorf("model %q is already downloading", modelID)
	}
	m.inFlight[modelID] = struct{}{}
	m.cancel[modelID] = cancel
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.cancel, modelID)
		delete(m.inFlight, modelID)
		m.mu.Unlock()
		cancel()
	}()

	target := filepath.Join(m.dir, model.FileName)
	if _, err := os.Stat(target); err == nil {
		emitProgress(progress, modelID, model.Name, 1)
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("could not check the file for model %q: %w", modelID, err)
	}

	req, err := http.NewRequestWithContext(downloadCtx, http.MethodGet, model.URL, nil)
	if err != nil {
		return fmt.Errorf("could not start the model download: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("could not download model %q: %w", modelID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("the server returned %s for model %q", resp.Status, modelID)
	}

	tmpPath := target + ".tmp"
	file, err := os.Create(tmpPath)
	if err != nil {
		return fmt.Errorf("could not create a temporary file for the model: %w", err)
	}

	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := copyWithProgress(file, resp.Body, resp.ContentLength, func(progressValue float64) {
		emitProgress(progress, modelID, model.Name, progressValue)
	}); err != nil {
		_ = file.Close()
		return fmt.Errorf("could not save the model download: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("could not close the downloaded model file: %w", err)
	}

	if err := os.Rename(tmpPath, target); err != nil {
		return fmt.Errorf("could not move the downloaded model into place: %w", err)
	}
	cleanup = false

	emitProgress(progress, modelID, model.Name, 1)
	return nil
}

func (m *Manager) Cancel(modelID string) {
	m.mu.Lock()
	cancel := m.cancel[modelID]
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
}

func (m *Manager) CancelAll() {
	m.mu.Lock()
	cancels := make([]context.CancelFunc, 0, len(m.cancel))
	for _, cancel := range m.cancel {
		cancels = append(cancels, cancel)
	}
	m.mu.Unlock()

	for _, cancel := range cancels {
		cancel()
	}
}

func (m *Manager) find(modelID string) (domain.ModelInfo, bool) {
	for _, model := range m.catalog {
		if model.ID == modelID {
			model.Path = filepath.Join(m.dir, model.FileName)
			return model, true
		}
	}
	return domain.ModelInfo{}, false
}

func copyWithProgress(dst io.Writer, src io.Reader, total int64, progress func(float64)) error {
	buf := make([]byte, 32*1024)
	var written int64

	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, err := dst.Write(buf[:n]); err != nil {
				return err
			}
			written += int64(n)
			if total > 0 {
				progress(float64(written) / float64(total))
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

func emitProgress(progress func(domain.ProgressEvent), modelID, message string, value float64) {
	if progress == nil {
		return
	}
	progress(domain.ProgressEvent{
		JobID:    modelID,
		Kind:     "model-download",
		Progress: value,
		Message:  message,
	})
}
