package session

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"H13Transcriber/internal/domain"
)

func TestStoreSaveAndLoadSession(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sessions")
	store := NewStore(dir)
	now := time.Date(2026, 5, 16, 12, 34, 56, 0, time.UTC)
	session := domain.TranscriptSession{
		ID:         "session-001",
		SourceName: "meeting.wav",
		CreatedAt:  now,
		Edited: []domain.TranscriptSegment{
			{ID: "segment-001", StartMS: 100, EndMS: 200, Text: "hello"},
		},
	}

	if err := store.Save(session); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	got, err := store.Load(session.ID)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got.SourceName != session.SourceName {
		t.Fatalf("SourceName = %q, want %q", got.SourceName, session.SourceName)
	}
	if !got.CreatedAt.Equal(session.CreatedAt) {
		t.Fatalf("CreatedAt = %s, want %s", got.CreatedAt, session.CreatedAt)
	}
	if len(got.Edited) != 1 || got.Edited[0] != session.Edited[0] {
		t.Fatalf("Edited = %#v, want %#v", got.Edited, session.Edited)
	}
}

func TestStoreSaveCreatesDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "sessions")
	store := NewStore(dir)

	if err := store.Save(domain.TranscriptSession{ID: "session-001"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	if info, err := os.Stat(dir); err != nil {
		t.Fatalf("Stat(%q) error = %v", dir, err)
	} else if !info.IsDir() {
		t.Fatalf("%q is not a directory", dir)
	}
}

func TestStoreLoadMissingReturnsError(t *testing.T) {
	_, err := NewStore(t.TempDir()).Load("missing")
	if err == nil {
		t.Fatal("Load() error = nil, want error")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("Load() error = %v, want os.ErrNotExist", err)
	}
}

func TestStoreSaveDoesNotLeaveTempFileAfterSuccess(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)

	if err := store.Save(domain.TranscriptSession{ID: "session-001"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	matches, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil {
		t.Fatalf("Glob() error = %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("temporary files left behind: %v", matches)
	}
}
