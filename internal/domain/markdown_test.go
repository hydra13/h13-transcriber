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
		Original: []TranscriptSegment{
			{ID: "original", StartMS: 0, EndMS: 1000, Text: "Do not export this."},
		},
		Edited: []TranscriptSegment{
			{ID: "empty", StartMS: 1000, EndMS: 1500, Text: "   "},
			{ID: "s1", StartMS: 2000, EndMS: 8000, Text: " Первый ответ. "},
			{ID: "s2", StartMS: 9000, EndMS: 16000, Text: "Второй ответ."},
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
		"[00:00:02 - 00:00:08] Первый ответ.",
		"[00:00:09 - 00:00:16] Второй ответ.",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("markdown does not contain %q:\n%s", want, got)
		}
	}

	for _, unwanted := range []string{"Do not export this.", "[00:00:01 - 00:00:01]"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("markdown contains skipped or original text %q:\n%s", unwanted, got)
		}
	}
}

func TestRenderMarkdownFallsBackToTranscriptTitle(t *testing.T) {
	session := TranscriptSession{
		SourceName: "   ",
	}

	got := RenderMarkdown(session, time.Date(2026, 5, 16, 10, 30, 0, 0, time.UTC))

	if !strings.HasPrefix(got, "# Transcript\n") {
		t.Fatalf("markdown title = %q, want Transcript fallback:\n%s", strings.SplitN(got, "\n", 2)[0], got)
	}
}

func TestRenderMarkdownEndsWithSingleTrailingNewline(t *testing.T) {
	session := TranscriptSession{
		SourceName: "empty.wav",
		Edited: []TranscriptSegment{
			{ID: "empty", StartMS: 0, EndMS: 1000, Text: "   "},
		},
	}

	got := RenderMarkdown(session, time.Date(2026, 5, 16, 10, 30, 0, 0, time.UTC))

	if !strings.HasSuffix(got, "\n") {
		t.Fatalf("markdown does not end with a newline:\n%q", got)
	}
	if strings.HasSuffix(got, "\n\n") {
		t.Fatalf("markdown ends with more than one trailing newline:\n%q", got)
	}
}

func TestRenderMarkdownFallsBackToOriginalSegments(t *testing.T) {
	session := TranscriptSession{
		SourceName: "original.wav",
		ModelName:  "Model",
		EngineID:   "whisper.cpp",
		Original: []TranscriptSegment{
			{ID: "original", StartMS: 1000, EndMS: 3000, Text: "Original text."},
		},
	}

	got := RenderMarkdown(session, time.Date(2026, 5, 16, 10, 30, 0, 0, time.UTC))

	if !strings.Contains(got, "[00:00:01 - 00:00:03] Original text.") {
		t.Fatalf("markdown does not contain original fallback segment:\n%s", got)
	}
}

func TestFormatTimestamp(t *testing.T) {
	tests := map[int64]string{
		-1000:   "00:00:00",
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
