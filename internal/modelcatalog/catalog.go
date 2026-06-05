package modelcatalog

import "H13Transcriber/internal/domain"

func DefaultWhisperModels() []domain.ModelInfo {
	return []domain.ModelInfo{
		{
			ID:          "whisper-large-v3-turbo-q5_0",
			Name:        "Whisper Large v3 Turbo Q5",
			FileName:    "ggml-large-v3-turbo-q5_0.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo-q5_0.bin?download=true",
			SizeBytes:   547 * 1024 * 1024,
			Description: "Рекомендуемый старт: меньше места на диске и быстрая локальная транскрипция.",
		},
		{
			ID:          "whisper-large-v3-turbo-q8_0",
			Name:        "Whisper Large v3 Turbo Q8",
			FileName:    "ggml-large-v3-turbo-q8_0.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo-q8_0.bin?download=true",
			SizeBytes:   834 * 1024 * 1024,
			Description: "Более точный quantized-вариант, если можно потратить больше памяти и времени.",
		},
		{
			ID:          "whisper-large-v3-turbo",
			Name:        "Whisper Large v3 Turbo",
			FileName:    "ggml-large-v3-turbo.bin",
			URL:         "https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-large-v3-turbo.bin?download=true",
			SizeBytes:   1536 * 1024 * 1024,
			Description: "Полный Turbo-профиль без квантизации для максимального качества этого семейства.",
		},
		{
			ID:          "distil-whisper-large-v3.5",
			Name:        "Distil-Whisper Large v3.5",
			FileName:    "ggml-distil-large-v3.5.bin",
			URL:         "https://huggingface.co/distil-whisper/distil-large-v3.5-ggml/resolve/main/ggml-model.bin?download=true",
			SizeBytes:   1519521155,
			Description: "Быстрая GGML-модель Distil-Whisper для локальной транскрипции через whisper.cpp.",
		},
	}
}
