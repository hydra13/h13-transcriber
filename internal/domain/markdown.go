package domain

import (
	"fmt"
	"strings"
	"time"
)

func RenderMarkdown(session TranscriptSession, exportedAt time.Time) string {
	segments := session.Original
	if len(session.Edited) > 0 {
		segments = session.Edited
	}

	title := strings.TrimSpace(session.SourceName)
	if title == "" {
		title = "Transcript"
	}

	var builder strings.Builder
	builder.WriteString("# ")
	builder.WriteString(title)
	builder.WriteString("\n\n")
	builder.WriteString("Created: ")
	builder.WriteString(exportedAt.Format("2006-01-02 15:04"))
	builder.WriteString("\n")
	builder.WriteString("Source: ")
	builder.WriteString(session.SourceName)
	builder.WriteString("\n")
	builder.WriteString("Model: ")
	builder.WriteString(session.ModelName)
	builder.WriteString("\n")
	builder.WriteString("Engine: ")
	builder.WriteString(session.EngineID)
	builder.WriteString("\n\n")
	builder.WriteString("## Transcript\n\n")

	for _, segment := range segments {
		text := strings.TrimSpace(segment.Text)
		if text == "" {
			continue
		}

		builder.WriteString("[")
		builder.WriteString(FormatTimestamp(segment.StartMS))
		builder.WriteString(" - ")
		builder.WriteString(FormatTimestamp(segment.EndMS))
		builder.WriteString("] ")
		builder.WriteString(text)
		builder.WriteString("\n")
	}

	return strings.TrimRight(builder.String(), "\n") + "\n"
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
