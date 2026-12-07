# H13Transcriber Implementation Plan

This plan records the implementation steps proposed on May 16, 2026. Current build and test commands are in the [project README](../../../README.md).

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal** — Build an MVP desktop app that opens MP3 and WAV files, downloads a local Whisper model, transcribes audio through the native whisper.cpp Go binding, and lets the user edit the transcript and export it to Markdown.

**Architecture** — A Wails app connects a React and TypeScript frontend to a Go backend. The backend contains shared domain types, a model catalog and manager, an audio decoder, a `TranscriptionEngine`, and a transcription service exposed through a small Wails API. The frontend calls backend methods and subscribes to Wails events for progress updates.

**Tech Stack:** Wails v2, Go 1.24+, React, TypeScript, Vite, Animate UI/shadcn-style components, Tailwind CSS v4, Motion, lucide-react, whisper.cpp Go binding, cgo.

---

## Repository layout

The proposed project layout assigns these responsibilities to each file.

- `main.go` starts Wails, parses `-i`, and passes the initial input to `App`.
- `app.go` exposes methods to Wails, holds the `context.Context`, and delegates to backend services.
- `Makefile` provides the `doctor`, `dev`, `test`, `build`, and `build-whisper` targets.
- `scripts/build-whisper.sh` builds `libwhisper.a` for the Go binding.
- `internal/domain/types.go` defines `AudioSource`, `ModelInfo`, `TranscriptSession`, `TranscriptSegment`, and progress events.
- `internal/domain/markdown.go` renders a `TranscriptSession` as Markdown.
- `internal/domain/markdown_test.go` tests Markdown export.
- `internal/modelcatalog/catalog.go` lists the available multilingual Whisper models.
- `internal/models/manager.go` manages the model directory, downloads, cancellation, and atomic saves.
- `internal/models/manager_test.go` tests model status, paths, and downloads using `httptest`.
- `internal/audio/decoder.go` defines the audio decoder interface and its input and output types.
- `internal/audio/beep_decoder.go` decodes WAV and MP3, mixes the audio down to mono, and resamples it at 16 kHz.
- `internal/audio/decoder_test.go` tests decoding with a WAV fixture and covers unsupported formats.
- `internal/engine/engine.go` defines the shared `TranscriptionEngine` interface.
- `internal/engine/whisper_engine.go` implements the engine using `whisper.cpp/bindings/go/pkg/whisper`.
- `internal/engine/fake_engine.go` provides a fake engine for service tests.
- `internal/transcription/service.go` passes source audio to the decoder and engine, then saves the resulting session.
- `internal/transcription/service_test.go` tests retries, cancellation, and job status.
- `internal/session/store.go` stores sessions as JSON.
- `internal/session/store_test.go` tests saving and loading sessions.
- `frontend/src/App.tsx` implements the main transcription workspace.
- `frontend/src/types.ts` defines the TypeScript counterparts of the Go data transfer types.
- `frontend/src/lib/events.ts` subscribes to Wails events.
- `frontend/src/lib/format.ts` formats timestamps and percentages.
- `frontend/src/components/ModelPanel.tsx` lists models and handles selection and downloads.
- `frontend/src/components/ImportPanel.tsx` handles dropped files and provides a file picker.
- `frontend/src/components/TranscriptEditor.tsx` lets users edit transcript segments.
- `frontend/src/components/Toolbar.tsx` shows status and provides controls for transcription and export.
- `frontend/src/components/ui/progress.tsx` contains the local Animate UI progress component.
- `frontend/src/components/ui/button.tsx` provides a shadcn/Animate-compatible button.
- `frontend/src/index.css` defines the Tailwind v4 theme and layout tokens.

## Task 1: Wails Toolchain and Project Scaffold

**Files:**
- Create: `Makefile`
- Create: `scripts/build-whisper.sh`
- Modify: `.gitignore`
- Modify: `main.go`
- Modify: `app.go`
- Modify: `wails.json`

- [ ] **Step 1: Check the installed tools**

Run:

```bash
go version
node --version
npm --version
command -v wails || true
```

The original development machine should have Go `1.24.2` or later, Node.js `22.x`, and npm `10.x`. The Wails CLI may still need to be installed.

- [ ] **Step 2: Install the Wails CLI if needed**

Run:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"
wails version
wails doctor
```

`wails version` should report Wails v2, and `wails doctor` should report no blocking issues on macOS.

- [ ] **Step 3: Generate the Wails scaffold in a temporary directory and copy it into the repository**

Run:

```bash
tmpdir="$(mktemp -d)"
wails init -n H13Transcriber -t react-ts -d "$tmpdir/H13Transcriber"
rsync -a "$tmpdir/H13Transcriber/" /Users/hydra13/sources/H13Transcriber/ \
  --exclude .git \
  --exclude docs
rm -rf "$tmpdir"
```

The scaffold should create `main.go`, `app.go`, `wails.json`, and `frontend/package.json` under the project root.

- [ ] **Step 4: Update `.gitignore`**

Create or modify `.gitignore` so it contains:

```gitignore
.DS_Store
.superpowers/
build/
dist/
frontend/dist/
frontend/node_modules/
models/
*.tmp
*.log
```

- [ ] **Step 5: Add the Makefile**

Create `Makefile`:

```makefile
.PHONY: doctor dev test test-go test-frontend build build-whisper

export PATH := $(PATH):$(shell go env GOPATH)/bin
export WHISPER_GO_DIR := $(CURDIR)/third_party/whisper.cpp/bindings/go
export WHISPER_BUILD_DIR := $(WHISPER_GO_DIR)/build
export C_INCLUDE_PATH := $(WHISPER_GO_DIR)/../../include:$(WHISPER_GO_DIR)/../..
export LIBRARY_PATH := $(WHISPER_BUILD_DIR)

doctor:
	wails doctor

dev:
	wails dev

test: test-go test-frontend

test-go:
	go test ./...

test-frontend:
	cd frontend && npm test -- --run

build-whisper:
	./scripts/build-whisper.sh

build: build-whisper
	wails build
```

- [ ] **Step 6: Add the initial whisper.cpp build script**

Create `scripts/build-whisper.sh`:

```bash
#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WHISPER_DIR="$ROOT_DIR/third_party/whisper.cpp"

if [[ ! -d "$WHISPER_DIR/.git" ]]; then
  echo "third_party/whisper.cpp is missing"
  echo "Run: git submodule add https://github.com/ggml-org/whisper.cpp third_party/whisper.cpp"
  exit 1
fi

make -C "$WHISPER_DIR/bindings/go" whisper
```

Run:

```bash
chmod +x scripts/build-whisper.sh
```

- [ ] **Step 7: Verify the scaffold**

Run:

```bash
npm --prefix frontend install
npm --prefix frontend run build
go test ./...
```

Expected: Go tests pass; frontend build passes.

- [ ] **Step 8: Commit**

```bash
git add .gitignore Makefile scripts/build-whisper.sh main.go app.go wails.json frontend go.mod go.sum
git commit -m "chore: scaffold Wails React app"
```

## Task 2: Domain Types and Markdown Export

**Files:**
- Create: `internal/domain/types.go`
- Create: `internal/domain/markdown.go`
- Create: `internal/domain/markdown_test.go`

- [ ] **Step 1: Write a failing test for Markdown export**

Create `internal/domain/markdown_test.go`:

```go
package domain

import (
	"strings"
	"testing"
	"time"
)

func TestRenderMarkdownUsesEditedSegmentsAndMetadata(t *testing.T) {
	session := TranscriptSession{
		ID:         "session-1",
		SourcePath: "/audio/interview.mp3",
		SourceName: "interview.mp3",
		CreatedAt:  time.Date(2026, 5, 16, 8, 20, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2026, 5, 16, 9, 0, 0, 0, time.UTC),
		ModelID:    "whisper-v3-medium",
		ModelName:  "Whisper V3 Medium",
		EngineID:   "whisper.cpp",
		Edited: []TranscriptSegment{
			{ID: "s1", StartMS: 2000, EndMS: 8000, Text: "First answer."},
			{ID: "s2", StartMS: 9000, EndMS: 16000, Text: "Second answer."},
		},
	}

	got := RenderMarkdown(session, time.Date(2026, 5, 16, 10, 30, 0, 0, time.UTC))

	for _, want := range []string{
		"# interview.mp3",
		"Created: 2026-05-16 10:30",
		"Source: interview.mp3",
		"Model: Whisper V3 Medium",
		"Engine: whisper.cpp",
		"## Transcript",
		"[00:00:02 - 00:00:08] First answer.",
		"[00:00:09 - 00:00:16] Second answer.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("markdown does not contain %q:\n%s", want, got)
		}
	}
}

func TestFormatTimestamp(t *testing.T) {
	tests := map[int64]string{
		0:       "00:00:00",
		2000:    "00:00:02",
		65000:   "00:01:05",
		3661000: "01:01:01",
	}

	for input, want := range tests {
		if got := FormatTimestamp(input); got != want {
			t.Fatalf("FormatTimestamp(%d) = %q, want %q", input, got, want)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
go test ./internal/domain
```

Expected: FAIL because package `internal/domain` does not exist.

- [ ] **Step 3: Add the domain types**

Create `internal/domain/types.go`:

```go
package domain

import "time"

type AudioSource struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	Size     int64  `json:"size"`
	Duration int64  `json:"durationMs"`
}

type ModelInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	FileName    string `json:"fileName"`
	URL         string `json:"url"`
	SizeBytes   int64  `json:"sizeBytes"`
	Description string `json:"description"`
	Downloaded  bool   `json:"downloaded"`
	Path        string `json:"path"`
}

type TranscriptSession struct {
	ID         string              `json:"id"`
	SourcePath string              `json:"sourcePath"`
	SourceName string              `json:"sourceName"`
	CreatedAt  time.Time           `json:"createdAt"`
	UpdatedAt  time.Time           `json:"updatedAt"`
	ModelID    string              `json:"modelId"`
	ModelName  string              `json:"modelName"`
	EngineID   string              `json:"engineId"`
	Original   []TranscriptSegment `json:"original"`
	Edited     []TranscriptSegment `json:"edited"`
}

type TranscriptSegment struct {
	ID      string `json:"id"`
	StartMS int64  `json:"startMs"`
	EndMS   int64  `json:"endMs"`
	Text    string `json:"text"`
	Speaker string `json:"speaker,omitempty"`
}

type ProgressEvent struct {
	JobID    string  `json:"jobId"`
	Kind     string  `json:"kind"`
	Progress float64 `json:"progress"`
	Message  string  `json:"message"`
}
```

- [ ] **Step 4: Implement Markdown export**

Create `internal/domain/markdown.go`:

```go
package domain

import (
	"fmt"
	"strings"
	"time"
)

func RenderMarkdown(session TranscriptSession, exportedAt time.Time) string {
	var b strings.Builder
	title := session.SourceName
	if strings.TrimSpace(title) == "" {
		title = "Transcript"
	}

	fmt.Fprintf(&b, "# %s\n\n", title)
	fmt.Fprintf(&b, "Created: %s\n", exportedAt.Format("2006-01-02 15:04"))
	fmt.Fprintf(&b, "Source: %s\n", session.SourceName)
	fmt.Fprintf(&b, "Model: %s\n", session.ModelName)
	fmt.Fprintf(&b, "Engine: %s\n\n", session.EngineID)
	b.WriteString("## Transcript\n\n")

	segments := session.Edited
	if len(segments) == 0 {
		segments = session.Original
	}

	for _, segment := range segments {
		text := strings.TrimSpace(segment.Text)
		if text == "" {
			continue
		}
		fmt.Fprintf(&b, "[%s - %s] %s\n", FormatTimestamp(segment.StartMS), FormatTimestamp(segment.EndMS), text)
	}

	return strings.TrimRight(b.String(), "\n") + "\n"
}

func FormatTimestamp(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	totalSeconds := ms / 1000
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	seconds := totalSeconds % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}
```

- [ ] **Step 5: Run test to verify it passes**

Run:

```bash
go test ./internal/domain
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/domain
git commit -m "feat: add transcript domain and markdown export"
```

## Task 3: Model Catalog and Download Manager

**Files:**
- Create: `internal/modelcatalog/catalog.go`
- Create: `internal/models/manager.go`
- Create: `internal/models/manager_test.go`

- [ ] **Step 1: Write failing tests for the model manager**

Create `internal/models/manager_test.go`:

```go
package models

import (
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
	model := domain.ModelInfo{ID: "small", FileName: "ggml-small.bin", Name: "Small"}
	if err := os.WriteFile(filepath.Join(dir, model.FileName), []byte("model"), 0o644); err != nil {
		t.Fatal(err)
	}

	manager := NewManager(dir, []domain.ModelInfo{model})
	models, err := manager.ListModels()
	if err != nil {
		t.Fatal(err)
	}

	if len(models) != 1 || !models[0].Downloaded {
		t.Fatalf("expected downloaded model, got %#v", models)
	}
}

func TestDownloadModelWritesAtomicallyAndReportsProgress(t *testing.T) {
	dir := t.TempDir()
	payload := []byte("fake-model-data")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "15")
		_, _ = w.Write(payload)
	}))
	defer server.Close()

	model := domain.ModelInfo{ID: "small", FileName: "ggml-small.bin", URL: server.URL, Name: "Small"}
	manager := NewManager(dir, []domain.ModelInfo{model})

	var lastProgress float64
	err := manager.Download(context.Background(), "small", func(event domain.ProgressEvent) {
		lastProgress = event.Progress
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(dir, model.FileName))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("downloaded payload = %q", string(got))
	}
	if lastProgress != 1 {
		t.Fatalf("last progress = %f, want 1", lastProgress)
	}
	if _, err := os.Stat(filepath.Join(dir, model.FileName+".tmp")); !os.IsNotExist(err) {
		t.Fatalf("temporary file should not remain, err=%v", err)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run:

```bash
go test ./internal/models
```

Expected: FAIL because package implementation does not exist.

- [ ] **Step 3: Add the model catalog**

Create `internal/modelcatalog/catalog.go`:

```go
package modelcatalog

import "H13Transcriber/internal/domain"

func DefaultWhisperModels() []domain.ModelInfo {
	return []domain.ModelInfo{
		{
			ID:          "whisper-v3-large",
			Name:        "Whisper V3 Large",
			FileName:    "ggml-large-v3-turbo.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo.bin?download=true",
			SizeBytes:   1624 * 1000 * 1000,
			Description: "Highest quality for long interviews.",
		},
		{
			ID:          "whisper-v3-medium",
			Name:        "Whisper V3 Medium",
			FileName:    "ggml-large-v3-turbo-q8_0.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo-q8_0.bin?download=true",
			SizeBytes:   874 * 1000 * 1000,
			Description: "Balances speed and quality.",
		},
		{
			ID:          "whisper-v3-small",
			Name:        "Whisper V3 Small",
			FileName:    "ggml-large-v3-turbo-q5_0.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo-q5_0.bin?download=true",
			SizeBytes:   574 * 1000 * 1000,
			Description: "Fast draft transcription.",
		},
	}
}
```

- [ ] **Step 4: Implement the model manager**

Create `internal/models/manager.go`:

```go
package models

import (
	"context"
	"errors"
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
	mu      sync.Mutex
	cancel  map[string]context.CancelFunc
}

func NewManager(dir string, catalog []domain.ModelInfo) *Manager {
	return &Manager{dir: dir, catalog: catalog, cancel: map[string]context.CancelFunc{}}
}

func (m *Manager) ListModels() ([]domain.ModelInfo, error) {
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return nil, err
	}
	result := make([]domain.ModelInfo, 0, len(m.catalog))
	for _, model := range m.catalog {
		model.Path = filepath.Join(m.dir, model.FileName)
		_, err := os.Stat(model.Path)
		model.Downloaded = err == nil
		result = append(result, model)
	}
	return result, nil
}

func (m *Manager) Download(ctx context.Context, modelID string, progress func(domain.ProgressEvent)) error {
	model, ok := m.find(modelID)
	if !ok {
		return fmt.Errorf("model %q not found", modelID)
	}
	if err := os.MkdirAll(m.dir, 0o755); err != nil {
		return err
	}

	target := filepath.Join(m.dir, model.FileName)
	if _, err := os.Stat(target); err == nil {
		progress(domain.ProgressEvent{Kind: "model-download", JobID: modelID, Progress: 1, Message: "already downloaded"})
		return nil
	}

	ctx, cancel := context.WithCancel(ctx)
	m.mu.Lock()
	m.cancel[modelID] = cancel
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		delete(m.cancel, modelID)
		m.mu.Unlock()
	}()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, model.URL, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("download failed: %s", resp.Status)
	}

	tmp := target + ".tmp"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	defer out.Close()

	var written int64
	total := resp.ContentLength
	buf := make([]byte, 256*1024)
	for {
		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				_ = os.Remove(tmp)
				return err
			}
			written += int64(n)
			if total > 0 {
				progress(domain.ProgressEvent{Kind: "model-download", JobID: modelID, Progress: float64(written) / float64(total), Message: model.Name})
			} else {
				progress(domain.ProgressEvent{Kind: "model-download", JobID: modelID, Progress: 0, Message: model.Name})
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			_ = os.Remove(tmp)
			return readErr
		}
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	progress(domain.ProgressEvent{Kind: "model-download", JobID: modelID, Progress: 1, Message: model.Name})
	return nil
}

func (m *Manager) Cancel(modelID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if cancel, ok := m.cancel[modelID]; ok {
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
```

- [ ] **Step 5: Run tests to verify they pass**

Run:

```bash
go test ./internal/modelcatalog ./internal/models
```

Expected: PASS.

- [ ] **Step 6: Commit**

```bash
git add internal/modelcatalog internal/models
git commit -m "feat: add model catalog and download manager"
```

## Task 4: Audio Decoder

**Files:**
- Create: `internal/audio/decoder.go`
- Create: `internal/audio/beep_decoder.go`
- Create: `internal/audio/decoder_test.go`
- Modify: `go.mod`
- Modify: `go.sum`

- [ ] **Step 1: Add the audio decoder dependencies**

Run:

```bash
go get github.com/faiface/beep@latest
go get github.com/faiface/beep/mp3@latest
go get github.com/faiface/beep/wav@latest
```

`go.mod` should now include `github.com/faiface/beep`.

- [ ] **Step 2: Write failing tests for WAV decoding**

Create `internal/audio/decoder_test.go`:

```go
package audio

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestDecodeWAVReturns16kMonoFloat32(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tone.wav")
	writeTestWAV(t, path, 8000, []int16{0, 1000, -1000, 500})

	decoder := NewBeepDecoder()
	input, err := decoder.Decode(path)
	if err != nil {
		t.Fatal(err)
	}
	if input.SampleRate != 16000 {
		t.Fatalf("sample rate = %d, want 16000", input.SampleRate)
	}
	if input.DurationMS <= 0 {
		t.Fatalf("duration should be positive")
	}
	if len(input.Samples) == 0 {
		t.Fatalf("samples should not be empty")
	}
	for _, sample := range input.Samples {
		if math.IsNaN(float64(sample)) || sample < -1 || sample > 1 {
			t.Fatalf("sample out of range: %f", sample)
		}
	}
}

func TestDecodeRejectsUnsupportedExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(path, []byte("not audio"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := NewBeepDecoder().Decode(path)
	if err == nil {
		t.Fatalf("expected unsupported extension error")
	}
}

func writeTestWAV(t *testing.T, path string, sampleRate int, samples []int16) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	dataSize := uint32(len(samples) * 2)
	byteRate := uint32(sampleRate * 2)
	blockAlign := uint16(2)

	_, _ = f.Write([]byte("RIFF"))
	_ = binary.Write(f, binary.LittleEndian, uint32(36)+dataSize)
	_, _ = f.Write([]byte("WAVEfmt "))
	_ = binary.Write(f, binary.LittleEndian, uint32(16))
	_ = binary.Write(f, binary.LittleEndian, uint16(1))
	_ = binary.Write(f, binary.LittleEndian, uint16(1))
	_ = binary.Write(f, binary.LittleEndian, uint32(sampleRate))
	_ = binary.Write(f, binary.LittleEndian, byteRate)
	_ = binary.Write(f, binary.LittleEndian, blockAlign)
	_ = binary.Write(f, binary.LittleEndian, uint16(16))
	_, _ = f.Write([]byte("data"))
	_ = binary.Write(f, binary.LittleEndian, dataSize)
	for _, sample := range samples {
		_ = binary.Write(f, binary.LittleEndian, sample)
	}
}
```

- [ ] **Step 3: Run tests to verify they fail**

Run:

```bash
go test ./internal/audio
```

Expected: FAIL because `NewBeepDecoder` is undefined.

- [ ] **Step 4: Add the decoder interface**

Create `internal/audio/decoder.go`:

```go
package audio

type PCMInput struct {
	Samples    []float32
	SampleRate int
	DurationMS int64
}

type Decoder interface {
	Decode(path string) (PCMInput, error)
}
```

- [ ] **Step 5: Implement `BeepDecoder`**

Create `internal/audio/beep_decoder.go`:

```go
package audio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/faiface/beep"
	"github.com/faiface/beep/mp3"
	"github.com/faiface/beep/wav"
)

const targetSampleRate = beep.SampleRate(16000)

type BeepDecoder struct{}

func NewBeepDecoder() *BeepDecoder {
	return &BeepDecoder{}
}

func (d *BeepDecoder) Decode(path string) (PCMInput, error) {
	file, err := os.Open(path)
	if err != nil {
		return PCMInput{}, err
	}
	defer file.Close()

	streamer, format, err := decodeByExtension(path, file)
	if err != nil {
		return PCMInput{}, err
	}
	defer streamer.Close()

	resampled := beep.Resample(4, format.SampleRate, targetSampleRate, streamer)
	buffer := make([][2]float64, 2048)
	samples := make([]float32, 0)
	for {
		n, ok := resampled.Stream(buffer)
		for i := 0; i < n; i++ {
			mono := (buffer[i][0] + buffer[i][1]) / 2
			if mono > 1 {
				mono = 1
			}
			if mono < -1 {
				mono = -1
			}
			samples = append(samples, float32(mono))
		}
		if !ok {
			break
		}
	}

	durationMS := int64(float64(len(samples)) / float64(targetSampleRate) * 1000)
	return PCMInput{Samples: samples, SampleRate: int(targetSampleRate), DurationMS: durationMS}, nil
}

func decodeByExtension(path string, file *os.File) (beep.StreamSeekCloser, beep.Format, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".wav":
		return wav.Decode(file)
	case ".mp3":
		return mp3.Decode(file)
	default:
		return nil, beep.Format{}, fmt.Errorf("unsupported audio format: %s", filepath.Ext(path))
	}
}
```

- [ ] **Step 6: Run tests to verify they pass**

Run:

```bash
go test ./internal/audio
```

Expected: PASS.

- [ ] **Step 7: Commit**

```bash
git add go.mod go.sum internal/audio
git commit -m "feat: add audio decoder"
```

## Task 5: Whisper.cpp Native Binding

**Files:**
- Modify: `.gitmodules`
- Modify: `scripts/build-whisper.sh`
- Create: `internal/engine/engine.go`
- Create: `internal/engine/whisper_engine.go`
- Create: `internal/engine/fake_engine.go`
- Create: `internal/engine/engine_test.go`
- Modify: `go.mod`
- Modify: `go.sum`

- [ ] **Step 1: Add the whisper.cpp submodule**

Run:

```bash
git submodule add https://github.com/ggml-org/whisper.cpp third_party/whisper.cpp
git submodule update --init --recursive
```

Expected: `third_party/whisper.cpp/bindings/go` exists.

- [ ] **Step 2: Add the Go binding dependency**

Run:

```bash
go get github.com/ggerganov/whisper.cpp/bindings/go/pkg/whisper@latest
```

Expected: `go.mod` contains `github.com/ggerganov/whisper.cpp/bindings/go`.

- [ ] **Step 3: Verify the libwhisper build**

Run:

```bash
./scripts/build-whisper.sh
test -f third_party/whisper.cpp/bindings/go/build/libwhisper.a
```

Expected: `libwhisper.a` exists.

- [ ] **Step 4: Test the engine contract with a fake engine**

Create `internal/engine/engine_test.go`:

```go
package engine

import (
	"context"
	"testing"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
)

func TestFakeEngineReturnsSegments(t *testing.T) {
	e := NewFakeEngine([]domain.TranscriptSegment{
		{ID: "s1", StartMS: 0, EndMS: 1000, Text: "hello"},
	})
	got, err := e.Transcribe(context.Background(), audio.PCMInput{Samples: []float32{0, 0.1}, SampleRate: 16000}, TranscriptionOptions{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Text != "hello" {
		t.Fatalf("segments = %#v", got)
	}
}
```

- [ ] **Step 5: Run tests to verify they fail**

Run:

```bash
go test ./internal/engine
```

Expected: FAIL because `NewFakeEngine` is undefined.

- [ ] **Step 6: Add the engine interface and fake engine**

Create `internal/engine/engine.go`:

```go
package engine

import (
	"context"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
)

type TranscriptionOptions struct {
	Language          string
	TranslateToEnglish bool
	SuppressBlank     bool
	UseBeamSearch     bool
	BeamSize          int
	InitialPrompt     string
}

type TranscriptionEngine interface {
	ID() string
	LoadModel(ctx context.Context, model domain.ModelInfo) error
	Transcribe(ctx context.Context, input audio.PCMInput, options TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error)
	Close() error
}
```

Create `internal/engine/fake_engine.go`:

```go
package engine

import (
	"context"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
)

type FakeEngine struct {
	segments []domain.TranscriptSegment
}

func NewFakeEngine(segments []domain.TranscriptSegment) *FakeEngine {
	return &FakeEngine{segments: segments}
}

func (e *FakeEngine) ID() string {
	return "fake"
}

func (e *FakeEngine) LoadModel(ctx context.Context, model domain.ModelInfo) error {
	return ctx.Err()
}

func (e *FakeEngine) Transcribe(ctx context.Context, input audio.PCMInput, options TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if progress != nil {
		progress(domain.ProgressEvent{Kind: "transcription", Progress: 1, Message: "fake"})
	}
	return e.segments, nil
}

func (e *FakeEngine) Close() error {
	return nil
}
```

- [ ] **Step 7: Add WhisperEngine implementation**

Create `internal/engine/whisper_engine.go`:

```go
package engine

import (
	"context"
	"fmt"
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

func NewWhisperEngine() *WhisperEngine {
	return &WhisperEngine{}
}

func (e *WhisperEngine) ID() string {
	return "whisper.cpp"
}

func (e *WhisperEngine) LoadModel(ctx context.Context, model domain.ModelInfo) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.model != nil && e.modelID == model.ID {
		return nil
	}
	if e.model != nil {
		e.model.Close()
		e.model = nil
	}
	loaded, err := whisper.New(model.Path)
	if err != nil {
		return fmt.Errorf("load whisper model: %w", err)
	}
	e.model = loaded
	e.modelID = model.ID
	return nil
}

func (e *WhisperEngine) Transcribe(ctx context.Context, input audio.PCMInput, options TranscriptionOptions, progress func(domain.ProgressEvent)) ([]domain.TranscriptSegment, error) {
	e.mu.Lock()
	model := e.model
	e.mu.Unlock()
	if model == nil {
		return nil, fmt.Errorf("whisper model is not loaded")
	}
	wctx, err := model.NewContext()
	if err != nil {
		return nil, fmt.Errorf("create whisper context: %w", err)
	}
	if err := wctx.SetLanguage(normalizeLanguage(options.Language)); err != nil {
		return nil, err
	}
	wctx.SetTranslate(options.TranslateToEnglish)
	wctx.SetThreads(uint(max(2, min(runtime.NumCPU(), 8))))
	if strings.TrimSpace(options.InitialPrompt) != "" {
		wctx.SetInitialPrompt(options.InitialPrompt)
	}

	if progress != nil {
		progress(domain.ProgressEvent{Kind: "transcription", Progress: 0.10, Message: "processing"})
	}
	if err := wctx.Process(input.Samples, nil, nil, func(p int) {
		if progress != nil {
			progress(domain.ProgressEvent{Kind: "transcription", Progress: 0.10 + float64(p)/100*0.85, Message: "processing"})
		}
	}); err != nil {
		return nil, fmt.Errorf("whisper process: %w", err)
	}

	segments := make([]domain.TranscriptSegment, 0)
	for {
		segment, err := wctx.NextSegment()
		if err != nil {
			break
		}
		segments = append(segments, domain.TranscriptSegment{
			ID:      fmt.Sprintf("segment-%03d", len(segments)+1),
			StartMS: segment.Start.Milliseconds(),
			EndMS:   segment.End.Milliseconds(),
			Text:    strings.TrimSpace(segment.Text),
		})
	}
	if progress != nil {
		progress(domain.ProgressEvent{Kind: "transcription", Progress: 1, Message: "done"})
	}
	return segments, nil
}

func (e *WhisperEngine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.model != nil {
		e.model.Close()
		e.model = nil
	}
	return nil
}

func normalizeLanguage(language string) string {
	if language == "" || language == "auto" {
		return "auto"
	}
	return language
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
```

- [ ] **Step 8: Run engine tests**

Run:

```bash
C_INCLUDE_PATH="$(pwd)/third_party/whisper.cpp/include:$(pwd)/third_party/whisper.cpp" \
LIBRARY_PATH="$(pwd)/third_party/whisper.cpp/bindings/go/build" \
go test ./internal/engine
```

Expected: PASS. If Go binding method names differ, inspect `third_party/whisper.cpp/bindings/go/pkg/whisper/*.go`, update `whisper_engine.go` to the actual method names, then rerun this exact command.

- [ ] **Step 9: Commit**

```bash
git add .gitmodules third_party/whisper.cpp scripts/build-whisper.sh go.mod go.sum internal/engine
git commit -m "feat: add whisper engine binding"
```

## Task 6: Session Store and Transcription Service

**Files:**
- Create: `internal/session/store.go`
- Create: `internal/session/store_test.go`
- Create: `internal/transcription/service.go`
- Create: `internal/transcription/service_test.go`

- [ ] **Step 1: Write tests for the session store**

Create `internal/session/store_test.go`:

```go
package session

import (
	"testing"
	"time"

	"H13Transcriber/internal/domain"
)

func TestStoreSavesAndLoadsSession(t *testing.T) {
	store := NewStore(t.TempDir())
	input := domain.TranscriptSession{
		ID: "session-1", SourceName: "interview.mp3", CreatedAt: time.Now(),
		Edited: []domain.TranscriptSegment{{ID: "s1", Text: "hello"}},
	}
	if err := store.Save(input); err != nil {
		t.Fatal(err)
	}
	got, err := store.Load("session-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.SourceName != "interview.mp3" || len(got.Edited) != 1 {
		t.Fatalf("loaded session = %#v", got)
	}
}
```

- [ ] **Step 2: Run store test to verify it fails**

Run:

```bash
go test ./internal/session
```

Expected: FAIL because `NewStore` is undefined.

- [ ] **Step 3: Implement the JSON store**

Create `internal/session/store.go`:

```go
package session

import (
	"encoding/json"
	"os"
	"path/filepath"

	"H13Transcriber/internal/domain"
)

type Store struct {
	dir string
}

func NewStore(dir string) *Store {
	return &Store{dir: dir}
}

func (s *Store) Save(session domain.TranscriptSession) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.dir, session.ID+".json.tmp")
	target := filepath.Join(s.dir, session.ID+".json")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

func (s *Store) Load(id string) (domain.TranscriptSession, error) {
	data, err := os.ReadFile(filepath.Join(s.dir, id+".json"))
	if err != nil {
		return domain.TranscriptSession{}, err
	}
	var session domain.TranscriptSession
	if err := json.Unmarshal(data, &session); err != nil {
		return domain.TranscriptSession{}, err
	}
	return session, nil
}
```

- [ ] **Step 4: Test the transcription service with a fake engine**

Create `internal/transcription/service_test.go`:

```go
package transcription

import (
	"context"
	"path/filepath"
	"testing"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/engine"
	"H13Transcriber/internal/session"
)

type fakeDecoder struct{}

func (fakeDecoder) Decode(path string) (audio.PCMInput, error) {
	return audio.PCMInput{Samples: []float32{0, 0.1}, SampleRate: 16000, DurationMS: 1000}, nil
}

func TestServiceCreatesSessionFromEngineSegments(t *testing.T) {
	store := session.NewStore(filepath.Join(t.TempDir(), "sessions"))
	e := engine.NewFakeEngine([]domain.TranscriptSegment{{ID: "s1", StartMS: 0, EndMS: 1000, Text: "hello"}})
	service := NewService(fakeDecoder{}, e, store)

	got, err := service.Transcribe(context.Background(), Request{
		Source: domain.AudioSource{Path: "/tmp/interview.mp3", Name: "interview.mp3"},
		Model:  domain.ModelInfo{ID: "m1", Name: "Model", Path: "/tmp/model.bin"},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got.SourceName != "interview.mp3" || len(got.Edited) != 1 || got.Edited[0].Text != "hello" {
		t.Fatalf("session = %#v", got)
	}
}
```

- [ ] **Step 5: Run service test to verify it fails**

Run:

```bash
go test ./internal/transcription
```

Expected: FAIL because `NewService` is undefined.

- [ ] **Step 6: Implement the transcription service**

Create `internal/transcription/service.go`:

```go
package transcription

import (
	"context"
	"time"

	"github.com/google/uuid"

	"H13Transcriber/internal/audio"
	"H13Transcriber/internal/domain"
	"H13Transcriber/internal/engine"
	"H13Transcriber/internal/session"
)

type Request struct {
	Source  domain.AudioSource
	Model   domain.ModelInfo
	Options engine.TranscriptionOptions
}

type Service struct {
	decoder audio.Decoder
	engine  engine.TranscriptionEngine
	store   *session.Store
}

func NewService(decoder audio.Decoder, engine engine.TranscriptionEngine, store *session.Store) *Service {
	return &Service{decoder: decoder, engine: engine, store: store}
}

func (s *Service) Transcribe(ctx context.Context, request Request, progress func(domain.ProgressEvent)) (domain.TranscriptSession, error) {
	if err := s.engine.LoadModel(ctx, request.Model); err != nil {
		return domain.TranscriptSession{}, err
	}
	input, err := s.decoder.Decode(request.Source.Path)
	if err != nil {
		return domain.TranscriptSession{}, err
	}
	segments, err := s.engine.Transcribe(ctx, input, request.Options, progress)
	if err != nil {
		return domain.TranscriptSession{}, err
	}
	now := time.Now()
	out := domain.TranscriptSession{
		ID:         uuid.NewString(),
		SourcePath: request.Source.Path,
		SourceName: request.Source.Name,
		CreatedAt:  now,
		UpdatedAt:  now,
		ModelID:    request.Model.ID,
		ModelName:  request.Model.Name,
		EngineID:   s.engine.ID(),
		Original:   segments,
		Edited:     append([]domain.TranscriptSegment(nil), segments...),
	}
	if err := s.store.Save(out); err != nil {
		return domain.TranscriptSession{}, err
	}
	return out, nil
}
```

Run:

```bash
go get github.com/google/uuid@latest
```

- [ ] **Step 7: Run tests to verify they pass**

Run:

```bash
go test ./internal/session ./internal/transcription
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add go.mod go.sum internal/session internal/transcription
git commit -m "feat: add transcription sessions"
```

## Task 7: Wails API, Events, and the `-i` Flag

**Files:**
- Modify: `main.go`
- Modify: `app.go`
- Create: `internal/paths/paths.go`
- Create: `internal/paths/paths_test.go`

- [ ] **Step 1: Write tests for application directory paths**

Create `internal/paths/paths_test.go`:

```go
package paths

import "testing"

func TestAppDirsUseAppName(t *testing.T) {
	dirs := ForBase(t.TempDir())
	if dirs.Models == dirs.Sessions {
		t.Fatalf("models and sessions dirs should differ")
	}
	if dirs.Models == "" || dirs.Sessions == "" {
		t.Fatalf("dirs should not be empty: %#v", dirs)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
go test ./internal/paths
```

Expected: FAIL because package is missing.

- [ ] **Step 3: Implement the path helpers**

Create `internal/paths/paths.go`:

```go
package paths

import "path/filepath"

type Dirs struct {
	Base     string
	Models   string
	Sessions string
}

func ForBase(base string) Dirs {
	app := filepath.Join(base, "H13Transcriber")
	return Dirs{
		Base:     app,
		Models:   filepath.Join(app, "models"),
		Sessions: filepath.Join(app, "sessions"),
	}
}
```

- [ ] **Step 4: Handle the `-i` flag in `main.go`**

Modify `main.go` so the top-level flow is:

```go
package main

import (
	"embed"
	"flag"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	initialInput := flag.String("i", "", "audio file to open on startup")
	flag.Parse()

	app := NewApp(*initialInput)

	err := wails.Run(&options.App{
		Title:  "H13Transcriber",
		Width:  1180,
		Height: 760,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup: app.startup,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
```

- [ ] **Step 5: Expose the backend through Wails in `app.go`**

Modify `app.go` so it exposes methods:

```go
package main

import (
	"context"
	"os"
	"path/filepath"
	"time"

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
	ctx          context.Context
	initialPath  string
	modelManager *models.Manager
	service      *transcription.Service
}

func NewApp(initialPath string) *App {
	return &App{initialPath: initialPath}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	base, _ := os.UserConfigDir()
	dirs := paths.ForBase(base)
	a.modelManager = models.NewManager(dirs.Models, modelcatalog.DefaultWhisperModels())
	a.service = transcription.NewService(audio.NewBeepDecoder(), engine.NewWhisperEngine(), session.NewStore(dirs.Sessions))
}

func (a *App) GetInitialInput() (*domain.AudioSource, error) {
	if a.initialPath == "" {
		return nil, nil
	}
	return a.OpenAudioFile(a.initialPath)
}

func (a *App) OpenAudioFile(path string) (*domain.AudioSource, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	return &domain.AudioSource{Path: path, Name: filepath.Base(path), Size: info.Size()}, nil
}

func (a *App) PickAudioFile() (*domain.AudioSource, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose mp3 or wav audio",
		Filters: []runtime.FileFilter{{DisplayName: "Audio", Pattern: "*.mp3;*.wav"}},
	})
	if err != nil || path == "" {
		return nil, err
	}
	return a.OpenAudioFile(path)
}

func (a *App) ListModels() ([]domain.ModelInfo, error) {
	return a.modelManager.ListModels()
}

func (a *App) DownloadModel(modelID string) error {
	go func() {
		err := a.modelManager.Download(a.ctx, modelID, func(event domain.ProgressEvent) {
			runtime.EventsEmit(a.ctx, "model-download-progress", event)
		})
		if err != nil {
			runtime.EventsEmit(a.ctx, "model-download-error", map[string]string{"modelId": modelID, "error": err.Error()})
		}
	}()
	return nil
}

func (a *App) CancelModelDownload(modelID string) {
	a.modelManager.Cancel(modelID)
}

func (a *App) Transcribe(source domain.AudioSource, model domain.ModelInfo) (domain.TranscriptSession, error) {
	start := time.Now()
	session, err := a.service.Transcribe(a.ctx, transcription.Request{Source: source, Model: model}, func(event domain.ProgressEvent) {
		runtime.EventsEmit(a.ctx, "transcription-progress", event)
	})
	if err != nil {
		return domain.TranscriptSession{}, err
	}
	runtime.EventsEmit(a.ctx, "transcription-progress", domain.ProgressEvent{Kind: "transcription", Progress: 1, Message: time.Since(start).String()})
	return session, nil
}
```

- [ ] **Step 6: Run backend tests and generate Wails bindings**

Run:

```bash
go test ./...
wails generate module
```

Expected: Go tests pass; `frontend/wailsjs/go/main/App.d.ts` contains the exposed methods.

- [ ] **Step 7: Commit**

```bash
git add main.go app.go internal/paths frontend/wailsjs
git commit -m "feat: expose Wails transcription API"
```

## Task 8: Frontend Foundation With Animate UI

**Files:**
- Modify: `frontend/package.json`
- Modify: `frontend/src/index.css`
- Modify: `frontend/src/App.tsx`
- Create: `frontend/src/types.ts`
- Create: `frontend/src/lib/format.ts`
- Create: `frontend/src/components/ui/button.tsx`
- Create: `frontend/src/components/ui/progress.tsx`

- [ ] **Step 1: Install the frontend dependencies**

Run:

```bash
cd frontend
npm install tailwindcss @tailwindcss/vite motion lucide-react clsx tailwind-merge
npm install -D vitest @testing-library/react @testing-library/jest-dom jsdom
```

Expected: `package.json` contains runtime dependencies for Tailwind, Motion, lucide-react, clsx and tailwind-merge.

- [ ] **Step 2: Add the UI utilities**

Create `frontend/src/lib/format.ts`:

```ts
export function formatTimestamp(ms: number): string {
  const safe = Math.max(0, Math.floor(ms / 1000));
  const h = Math.floor(safe / 3600);
  const m = Math.floor((safe % 3600) / 60);
  const s = safe % 60;
  return [h, m, s].map((v) => String(v).padStart(2, "0")).join(":");
}

export function formatPercent(value: number): string {
  return `${Math.round(Math.max(0, Math.min(1, value)) * 100)}%`;
}
```

Create `frontend/src/types.ts`:

```ts
export type AudioSource = {
  path: string;
  name: string;
  size: number;
  durationMs: number;
};

export type ModelInfo = {
  id: string;
  name: string;
  fileName: string;
  url: string;
  sizeBytes: number;
  description: string;
  downloaded: boolean;
  path: string;
};

export type TranscriptSegment = {
  id: string;
  startMs: number;
  endMs: number;
  text: string;
  speaker?: string;
};

export type TranscriptSession = {
  id: string;
  sourcePath: string;
  sourceName: string;
  createdAt: string;
  updatedAt: string;
  modelId: string;
  modelName: string;
  engineId: string;
  original: TranscriptSegment[];
  edited: TranscriptSegment[];
};

export type ProgressEvent = {
  jobId: string;
  kind: string;
  progress: number;
  message: string;
};
```

- [ ] **Step 3: Add the basic UI components**

Create `frontend/src/components/ui/button.tsx`:

```tsx
import { ButtonHTMLAttributes } from "react";
import { clsx } from "clsx";

export function Button({ className, ...props }: ButtonHTMLAttributes<HTMLButtonElement>) {
  return (
    <button
      className={clsx(
        "inline-flex h-9 items-center justify-center gap-2 rounded-md border border-zinc-300 bg-white px-3 text-sm font-medium text-zinc-900 transition hover:bg-zinc-100 disabled:cursor-not-allowed disabled:opacity-50",
        className,
      )}
      {...props}
    />
  );
}
```

Create `frontend/src/components/ui/progress.tsx`:

```tsx
import { motion } from "motion/react";
import { formatPercent } from "../../lib/format";

type ProgressProps = {
  value: number;
  label: string;
};

export function Progress({ value, label }: ProgressProps) {
  const clamped = Math.max(0, Math.min(1, value));
  return (
    <div className="grid gap-1">
      <div className="flex items-center justify-between text-xs text-zinc-500">
        <span>{label}</span>
        <span>{formatPercent(clamped)}</span>
      </div>
      <div className="h-2 overflow-hidden rounded-full bg-zinc-200">
        <motion.div
          className="h-full rounded-full bg-emerald-500"
          initial={false}
          animate={{ width: `${clamped * 100}%` }}
          transition={{ stiffness: 80, damping: 20, type: "spring" }}
        />
      </div>
    </div>
  );
}
```

- [ ] **Step 4: Replace the starter CSS with the workspace styles**

Modify `frontend/src/index.css`:

```css
@import "tailwindcss";

:root {
  font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
  color: #18181b;
  background: #f6f7f9;
}

body {
  margin: 0;
  min-width: 960px;
  min-height: 100vh;
}

button,
textarea {
  font: inherit;
}
```

- [ ] **Step 5: Build frontend**

Run:

```bash
npm --prefix frontend run build
```

Expected: build passes.

- [ ] **Step 6: Commit**

```bash
git add frontend/package.json frontend/package-lock.json frontend/src
git commit -m "feat: add frontend foundation"
```

## Task 9: Frontend Workflow UI

**Files:**
- Modify: `frontend/src/App.tsx`
- Create: `frontend/src/components/ImportPanel.tsx`
- Create: `frontend/src/components/ModelPanel.tsx`
- Create: `frontend/src/components/TranscriptEditor.tsx`
- Create: `frontend/src/components/Toolbar.tsx`
- Create: `frontend/src/lib/events.ts`

- [ ] **Step 1: Add a helper for Wails events**

Create `frontend/src/lib/events.ts`:

```ts
import { EventsOn } from "../../wailsjs/runtime/runtime";

export function onWailsEvent<T>(name: string, handler: (payload: T) => void): () => void {
  const unsubscribe = EventsOn(name, (payload: T) => handler(payload));
  return () => unsubscribe();
}
```

- [ ] **Step 2: Add `ImportPanel`**

Create `frontend/src/components/ImportPanel.tsx`:

```tsx
import { Upload } from "lucide-react";
import { Button } from "./ui/button";
import { AudioSource } from "../types";

type Props = {
  source: AudioSource | null;
  onPick: () => void;
  onDropPath: (path: string) => void;
};

export function ImportPanel({ source, onPick, onDropPath }: Props) {
  return (
    <section
      className="flex min-h-40 flex-col items-center justify-center gap-3 rounded-md border border-dashed border-zinc-300 bg-white p-6"
      onDragOver={(event) => event.preventDefault()}
      onDrop={(event) => {
        event.preventDefault();
        const file = event.dataTransfer.files.item(0);
        if (file?.path) onDropPath(file.path);
      }}
    >
      <Upload className="h-8 w-8 text-zinc-500" />
      <div className="text-center">
        <div className="text-sm font-medium">{source ? source.name : "Drop mp3/wav interview file"}</div>
        <div className="text-xs text-zinc-500">{source ? source.path : "or choose a file manually"}</div>
      </div>
      <Button onClick={onPick}>Choose file</Button>
    </section>
  );
}
```

- [ ] **Step 3: Add `ModelPanel`**

Create `frontend/src/components/ModelPanel.tsx`:

```tsx
import { Download, Check } from "lucide-react";
import { ModelInfo, ProgressEvent } from "../types";
import { Button } from "./ui/button";
import { Progress } from "./ui/progress";

type Props = {
  models: ModelInfo[];
  selected: ModelInfo | null;
  progress: ProgressEvent | null;
  onSelect: (model: ModelInfo) => void;
  onDownload: (model: ModelInfo) => void;
};

export function ModelPanel({ models, selected, progress, onSelect, onDownload }: Props) {
  return (
    <section className="grid gap-2">
      {models.map((model) => {
        const activeProgress = progress?.jobId === model.id ? progress.progress : 0;
        return (
          <div key={model.id} className="rounded-md border border-zinc-200 bg-white p-3">
            <div className="flex items-start justify-between gap-3">
              <div>
                <div className="text-sm font-medium">{model.name}</div>
                <div className="text-xs text-zinc-500">{model.description}</div>
              </div>
              {model.downloaded ? (
                <Button onClick={() => onSelect(model)} className={selected?.id === model.id ? "border-emerald-500" : ""}>
                  {selected?.id === model.id && <Check className="h-4 w-4" />}
                  Select
                </Button>
              ) : (
                <Button onClick={() => onDownload(model)}>
                  <Download className="h-4 w-4" />
                  Download
                </Button>
              )}
            </div>
            {activeProgress > 0 && activeProgress < 1 && <div className="mt-3"><Progress value={activeProgress} label="Downloading" /></div>}
          </div>
        );
      })}
    </section>
  );
}
```

- [ ] **Step 4: Add `TranscriptEditor`**

Create `frontend/src/components/TranscriptEditor.tsx`:

```tsx
import { TranscriptSegment } from "../types";
import { formatTimestamp } from "../lib/format";

type Props = {
  segments: TranscriptSegment[];
  onChange: (segments: TranscriptSegment[]) => void;
};

export function TranscriptEditor({ segments, onChange }: Props) {
  if (segments.length === 0) {
    return <section className="rounded-md border border-zinc-200 bg-white p-6 text-sm text-zinc-500">Transcript will appear here.</section>;
  }
  return (
    <section className="grid max-h-[520px] gap-2 overflow-auto rounded-md border border-zinc-200 bg-white p-3">
      {segments.map((segment, index) => (
        <div key={segment.id} className="grid grid-cols-[150px_1fr] gap-3 rounded border border-zinc-100 p-2">
          <div className="text-xs tabular-nums text-zinc-500">
            {formatTimestamp(segment.startMs)} - {formatTimestamp(segment.endMs)}
          </div>
          <textarea
            className="min-h-16 resize-y rounded border border-zinc-200 p-2 text-sm outline-none focus:border-emerald-500"
            value={segment.text}
            onChange={(event) => {
              const next = [...segments];
              next[index] = { ...segment, text: event.target.value };
              onChange(next);
            }}
          />
        </div>
      ))}
    </section>
  );
}
```

- [ ] **Step 5: Add the toolbar**

Create `frontend/src/components/Toolbar.tsx`:

```tsx
import { FileText, Play } from "lucide-react";
import { Button } from "./ui/button";

type Props = {
  canTranscribe: boolean;
  canExport: boolean;
  isBusy: boolean;
  onTranscribe: () => void;
  onExport: () => void;
};

export function Toolbar({ canTranscribe, canExport, isBusy, onTranscribe, onExport }: Props) {
  return (
    <header className="flex h-14 items-center justify-between border-b border-zinc-200 bg-white px-4">
      <div className="text-sm font-semibold">H13Transcriber</div>
      <div className="flex gap-2">
        <Button disabled={!canTranscribe || isBusy} onClick={onTranscribe}>
          <Play className="h-4 w-4" />
          Transcribe
        </Button>
        <Button disabled={!canExport || isBusy} onClick={onExport}>
          <FileText className="h-4 w-4" />
          Export Markdown
        </Button>
      </div>
    </header>
  );
}
```

- [ ] **Step 6: Connect `App.tsx` to the Wails API**

Modify `frontend/src/App.tsx`:

```tsx
import { useEffect, useMemo, useState } from "react";
import { DownloadModel, GetInitialInput, ListModels, OpenAudioFile, PickAudioFile, Transcribe } from "../wailsjs/go/main/App";
import { ImportPanel } from "./components/ImportPanel";
import { ModelPanel } from "./components/ModelPanel";
import { Toolbar } from "./components/Toolbar";
import { TranscriptEditor } from "./components/TranscriptEditor";
import { onWailsEvent } from "./lib/events";
import { formatTimestamp } from "./lib/format";
import { AudioSource, ModelInfo, ProgressEvent, TranscriptSession, TranscriptSegment } from "./types";

export default function App() {
  const [source, setSource] = useState<AudioSource | null>(null);
  const [models, setModels] = useState<ModelInfo[]>([]);
  const [selectedModel, setSelectedModel] = useState<ModelInfo | null>(null);
  const [session, setSession] = useState<TranscriptSession | null>(null);
  const [segments, setSegments] = useState<TranscriptSegment[]>([]);
  const [progress, setProgress] = useState<ProgressEvent | null>(null);
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    ListModels().then(setModels);
    GetInitialInput().then((input) => input && setSource(input));
    return onWailsEvent<ProgressEvent>("model-download-progress", (event) => {
      setProgress(event);
      if (event.progress >= 1) void refreshModels();
    });
  }, []);

  const canTranscribe = useMemo(() => Boolean(source && selectedModel?.downloaded), [source, selectedModel]);
  const canExport = segments.length > 0;

  async function refreshModels() {
    const next = await ListModels();
    setModels(next);
    setSelectedModel((current) => {
      const replacement = next.find((model) => model.id === current?.id);
      return replacement || current;
    });
  }

  async function handlePick() {
    const picked = await PickAudioFile();
    if (picked) setSource(picked);
  }

  async function handleDropPath(path: string) {
    const opened = await OpenAudioFile(path);
    if (opened) setSource(opened);
  }

  async function handleDownload(model: ModelInfo) {
    await DownloadModel(model.id);
    window.setTimeout(refreshModels, 500);
  }

  async function handleTranscribe() {
    if (!source || !selectedModel) return;
    setBusy(true);
    try {
      const result = await Transcribe(source, selectedModel);
      setSession(result);
      setSegments(result.edited);
    } finally {
      setBusy(false);
    }
  }

  async function handleExport() {
    if (!session) return;
    const markdown = [
      `# ${session.sourceName}`,
      "",
      `Created: ${new Date().toISOString().slice(0, 16).replace("T", " ")}`,
      `Source: ${session.sourceName}`,
      `Model: ${selectedModel ? selectedModel.name : session.modelName}`,
      "Engine: whisper.cpp",
      "",
      "## Transcript",
      "",
      ...segments.map((segment) => `[${formatTimestamp(segment.startMs)} - ${formatTimestamp(segment.endMs)}] ${segment.text}`),
    ].join("\n");
    const blob = new Blob([markdown], { type: "text/markdown;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `${session.sourceName.replace(/\.[^.]+$/, "")}.md`;
    link.click();
    URL.revokeObjectURL(url);
  }

  return (
    <main className="min-h-screen bg-zinc-100">
      <Toolbar canTranscribe={canTranscribe} canExport={canExport} isBusy={busy} onTranscribe={handleTranscribe} onExport={handleExport} />
      <div className="grid grid-cols-[360px_1fr] gap-4 p-4">
        <aside className="grid content-start gap-4">
          <ImportPanel source={source} onPick={handlePick} onDropPath={handleDropPath} />
          <ModelPanel models={models} selected={selectedModel} progress={progress} onSelect={setSelectedModel} onDownload={handleDownload} />
        </aside>
        <TranscriptEditor segments={segments} onChange={setSegments} />
      </div>
    </main>
  );
}
```

- [ ] **Step 7: Run frontend build**

Run:

```bash
npm --prefix frontend run build
```

Expected: PASS.

- [ ] **Step 8: Commit**

```bash
git add frontend/src
git commit -m "feat: build transcription workflow UI"
```

## Task 10: Markdown Export Through Backend

**Files:**
- Modify: `app.go`
- Modify: `frontend/src/App.tsx`

- [ ] **Step 1: Verify that the session store can update an existing transcript**

The `Save(session)` method in `internal/session/store.go` already creates or updates a session by writing its JSON atomically.

Run:

```bash
go test ./internal/session ./internal/domain
```

Expected: PASS.

- [ ] **Step 2: Add backend methods for saving and exporting transcripts**

Append to `app.go`:

```go
func (a *App) SaveTranscript(transcript domain.TranscriptSession) error {
	base, _ := os.UserConfigDir()
	store := session.NewStore(paths.ForBase(base).Sessions)
	return store.Save(transcript)
}

func (a *App) ExportMarkdown(transcript domain.TranscriptSession) (string, error) {
	if err := a.SaveTranscript(transcript); err != nil {
		return "", err
	}
	stem := strings.TrimSuffix(transcript.SourceName, filepath.Ext(transcript.SourceName))
	if stem == "" {
		stem = "transcript"
	}
	target, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "Export Markdown",
		DefaultFilename: stem + ".md",
		Filters:         []runtime.FileFilter{{DisplayName: "Markdown", Pattern: "*.md"}},
	})
	if err != nil || target == "" {
		return "", err
	}
	markdown := domain.RenderMarkdown(transcript, time.Now())
	return target, os.WriteFile(target, []byte(markdown), 0o644)
}
```

Also add `strings` to `app.go` imports:

```go
"strings"
```

- [ ] **Step 3: Generate Wails bindings**

Run:

```bash
wails generate module
```

Expected: generated TypeScript contains `SaveTranscript` and `ExportMarkdown`.

- [ ] **Step 4: Call the backend export method from the frontend**

Modify imports in `frontend/src/App.tsx`:

```tsx
import { DownloadModel, ExportMarkdown, GetInitialInput, ListModels, OpenAudioFile, PickAudioFile, SaveTranscript, Transcribe } from "../wailsjs/go/main/App";
```

Replace `handleExport` with:

```tsx
async function handleExport() {
  if (!session) return;
  const next = { ...session, edited: segments };
  await SaveTranscript(next);
  await ExportMarkdown(next);
}
```

- [ ] **Step 5: Run tests and build**

Run:

```bash
go test ./...
npm --prefix frontend run build
```

Expected: both pass.

- [ ] **Step 6: Commit**

```bash
git add app.go frontend/src/App.tsx frontend/wailsjs internal/session
git commit -m "feat: export edited transcript markdown"
```

## Task 11: End-to-End Verification and Polish

**Files:**
- Modify: `README.md`
- Modify: `docs/superpowers/specs/2026-05-16-h13transcriber-design.md` only if implementation discoveries require a factual correction.

- [ ] **Step 1: Add development commands to the README**

Create `README.md`:

````md
# H13Transcriber

A desktop app for transcribing MP3 and WAV recordings locally, editing the resulting text, and exporting it to Markdown.

## Development

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"
git submodule update --init --recursive
make build-whisper
make test
make dev
```

## CLI input

```bash
./build/bin/H13Transcriber -i ~/interviews/interview.mp3
```
````

- [ ] **Step 2: Run the full set of checks**

Run:

```bash
make build-whisper
make test
npm --prefix frontend run build
```

Expected: all commands pass.

- [ ] **Step 3: Start the app**

Run:

```bash
make dev
```

Expected: Wails opens H13Transcriber window. Verify manually:

- choose file button opens a native dialog;
- drag-and-drop accepts `mp3`/`wav`;
- `-i` opens initial file when running built binary;
- model list appears;
- model download emits visible progress;
- transcription creates editable segments;
- export writes a Markdown file through the native save dialog.

- [ ] **Step 4: Browser verification for frontend layout**

If Wails dev server exposes a local frontend URL, open it in Browser and verify:

```bash
npm --prefix frontend run build
```

Expected visual checks:

- no overlapping text at desktop width;
- left model/import column remains usable;
- transcript editor scrolls independently;
- progress bars fit inside model cards.

- [ ] **Step 5: Commit**

```bash
git add README.md docs/superpowers/specs/2026-05-16-h13transcriber-design.md
git commit -m "docs: add development verification guide"
```

## Self-Review

Spec coverage:

- `mp3`/`wav`: Task 4.
- drag-and-drop, file picker, `-i`: Tasks 7 and 9.
- local Whisper models: Tasks 3 and 5.
- native whisper.cpp binding: Task 5.
- model download progress: Tasks 3, 7 and 9.
- editable result: Task 9.
- repeat transcription with another model: Tasks 6 and 9 allow choosing a different model and rerunning `Transcribe`.
- Markdown export after edits: Tasks 2 and 10.
- no speaker split in MVP: domain keeps optional `Speaker`, UI does not expose it.
- Documentation language: the original implementation plan and design specification were written in Russian.

Placeholder scan:

- Red-flag placeholder scan is clean; the plan contains concrete paths, commands and code snippets for every implementation step.

Type consistency:

- Go DTOs use `json` names mirrored by `frontend/src/types.ts`.
- `TranscriptSession.Edited` is used by domain Markdown, service output and frontend editor.
- Progress events consistently use `ProgressEvent` with `jobId`, `kind`, `progress`, `message`.
