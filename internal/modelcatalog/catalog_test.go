package modelcatalog

import (
	"strings"
	"testing"
	"unicode"
)

func TestDefaultWhisperModelsExposeTurboQuantizationProfiles(t *testing.T) {
	models := DefaultWhisperModels()
	if len(models) != 4 {
		t.Fatalf("DefaultWhisperModels() returned %d models, want 4", len(models))
	}

	want := []struct {
		id       string
		name     string
		fileName string
	}{
		{
			id:       "whisper-large-v3-turbo-q5_0",
			name:     "Whisper Large v3 Turbo Q5",
			fileName: "ggml-large-v3-turbo-q5_0.bin",
		},
		{
			id:       "whisper-large-v3-turbo-q8_0",
			name:     "Whisper Large v3 Turbo Q8",
			fileName: "ggml-large-v3-turbo-q8_0.bin",
		},
		{
			id:       "whisper-large-v3-turbo",
			name:     "Whisper Large v3 Turbo",
			fileName: "ggml-large-v3-turbo.bin",
		},
		{
			id:       "distil-whisper-large-v3.5",
			name:     "Distil-Whisper Large v3.5",
			fileName: "ggml-distil-large-v3.5.bin",
		},
	}

	for i, model := range models {
		if model.ID != want[i].id {
			t.Fatalf("model[%d].ID = %q, want %q", i, model.ID, want[i].id)
		}
		if model.Name != want[i].name {
			t.Fatalf("model[%d].Name = %q, want %q", i, model.Name, want[i].name)
		}
		if model.FileName != want[i].fileName {
			t.Fatalf("model[%d].FileName = %q, want %q", i, model.FileName, want[i].fileName)
		}
		if model.URL == "" {
			t.Fatalf("model[%d].URL is empty", i)
		}
		if model.SizeBytes <= 0 {
			t.Fatalf("model[%d].SizeBytes = %d, want positive", i, model.SizeBytes)
		}
		hasCyrillic := strings.ContainsFunc(model.Description, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) })
		if strings.TrimSpace(model.Description) == "" || hasCyrillic {
			t.Fatalf("model[%d] needs an English description, got %q", i, model.Description)
		}
	}
}

func TestDefaultWhisperModelsExposeDistilLargeV35GGML(t *testing.T) {
	var found bool
	for _, model := range DefaultWhisperModels() {
		if model.ID != "distil-whisper-large-v3.5" {
			continue
		}
		found = true
		if model.Name != "Distil-Whisper Large v3.5" {
			t.Fatalf("Name = %q, want Distil-Whisper Large v3.5", model.Name)
		}
		if model.FileName != "ggml-distil-large-v3.5.bin" {
			t.Fatalf("FileName = %q, want ggml-distil-large-v3.5.bin", model.FileName)
		}
		const wantURL = "https://huggingface.co/distil-whisper/distil-large-v3.5-ggml/resolve/main/ggml-model.bin?download=true"
		if model.URL != wantURL {
			t.Fatalf("URL = %q, want %q", model.URL, wantURL)
		}
		if model.SizeBytes != 1519521155 {
			t.Fatalf("SizeBytes = %d, want 1519521155", model.SizeBytes)
		}
		description := strings.ToLower(model.Description)
		for _, disallowed := range []string{"english only", "english-only"} {
			if strings.Contains(description, disallowed) {
				t.Fatalf("Description should not restrict the model to English: %q", model.Description)
			}
		}
	}
	if !found {
		t.Fatal("model distil-whisper-large-v3.5 not found")
	}
}

func TestDefaultWhisperModelsHaveUniqueIDsAndFiles(t *testing.T) {
	ids := map[string]struct{}{}
	files := map[string]struct{}{}

	for _, model := range DefaultWhisperModels() {
		if _, ok := ids[model.ID]; ok {
			t.Fatalf("duplicate model ID %q", model.ID)
		}
		ids[model.ID] = struct{}{}

		if _, ok := files[model.FileName]; ok {
			t.Fatalf("duplicate model file %q", model.FileName)
		}
		files[model.FileName] = struct{}{}
	}
}
