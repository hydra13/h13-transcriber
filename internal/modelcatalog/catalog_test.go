package modelcatalog

import "testing"

func TestDefaultWhisperModelsExposeTurboQuantizationProfiles(t *testing.T) {
	models := DefaultWhisperModels()
	if len(models) != 3 {
		t.Fatalf("DefaultWhisperModels() returned %d models, want 3", len(models))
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
