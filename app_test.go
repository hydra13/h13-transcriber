package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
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
