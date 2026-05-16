package main

import (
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
