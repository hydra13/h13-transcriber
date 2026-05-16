package session

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

func TestStoreSaveCreatesPrivateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "sessions")
	store := NewStore(dir)

	if err := store.Save(domain.TranscriptSession{ID: "session-001"}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("Stat(%q) error = %v", dir, err)
	}
	if got := info.Mode().Perm(); got != 0o700 {
		t.Fatalf("session dir permissions = %o, want 700", got)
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

func TestStoreLoadRejectsTraversalID(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sessions")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	outside := filepath.Join(root, "evil.json")
	if err := os.WriteFile(outside, []byte(`{"id":"../evil"}`), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	_, err := NewStore(dir).Load("../evil")
	if err == nil {
		t.Fatal("Load() error = nil, want invalid session id error")
	}
	if !strings.Contains(err.Error(), "invalid session id") {
		t.Fatalf("Load() error = %q, want invalid session id", err)
	}
}

func TestStoreSaveRejectsTraversalIDWithoutWritingOutsideDir(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "sessions")

	err := NewStore(dir).Save(domain.TranscriptSession{ID: "../evil"})
	if err == nil {
		t.Fatal("Save() error = nil, want invalid session id error")
	}
	if !strings.Contains(err.Error(), "invalid session id") {
		t.Fatalf("Save() error = %q, want invalid session id", err)
	}
	if _, err := os.Stat(filepath.Join(root, "evil.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("outside file Stat() error = %v, want os.ErrNotExist", err)
	}
	if _, err := os.Stat(filepath.Join(root, "evil.json.tmp")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("outside temp Stat() error = %v, want os.ErrNotExist", err)
	}
}

func TestStoreRejectsEmptySessionID(t *testing.T) {
	store := NewStore(t.TempDir())

	if err := store.Save(domain.TranscriptSession{}); err == nil {
		t.Fatal("Save() error = nil, want invalid session id error")
	} else if !strings.Contains(err.Error(), "invalid session id") {
		t.Fatalf("Save() error = %q, want invalid session id", err)
	}

	if _, err := store.Load(""); err == nil {
		t.Fatal("Load() error = nil, want invalid session id error")
	} else if !strings.Contains(err.Error(), "invalid session id") {
		t.Fatalf("Load() error = %q, want invalid session id", err)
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

func TestStoreConcurrentSaveSameIDDoesNotCollideOrLeaveTempFiles(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(dir)
	const writers = 10

	var wg sync.WaitGroup
	errs := make(chan error, writers)
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			errs <- store.Save(domain.TranscriptSession{
				ID:         "session-001",
				SourceName: "meeting.wav",
				Edited: []domain.TranscriptSegment{
					{ID: "segment-001", Text: strings.Repeat(string(rune('a'+index)), 4096)},
				},
			})
		}(i)
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		if err != nil {
			t.Fatalf("Save() error = %v", err)
		}
	}

	got, err := store.Load("session-001")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got.Edited) != 1 || len(got.Edited[0].Text) != 4096 {
		t.Fatalf("loaded session Edited = %#v, want one valid payload", got.Edited)
	}

	matches, err := filepath.Glob(filepath.Join(dir, "*.tmp"))
	if err != nil {
		t.Fatalf("Glob() error = %v", err)
	}
	if len(matches) != 0 {
		t.Fatalf("temporary files left behind: %v", matches)
	}
}
