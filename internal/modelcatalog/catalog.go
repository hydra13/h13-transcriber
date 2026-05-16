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
			Description: "Максимальное качество для длинных интервью.",
		},
		{
			ID:          "whisper-v3-medium",
			Name:        "Whisper V3 Medium",
			FileName:    "ggml-large-v3-turbo-q8_0.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo-q8_0.bin?download=true",
			SizeBytes:   874 * 1000 * 1000,
			Description: "Баланс скорости и качества.",
		},
		{
			ID:          "whisper-v3-small",
			Name:        "Whisper V3 Small",
			FileName:    "ggml-large-v3-turbo-q5_0.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo-q5_0.bin?download=true",
			SizeBytes:   574 * 1000 * 1000,
			Description: "Быстрый режим для черновой транскрипции.",
		},
	}
}
