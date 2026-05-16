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
