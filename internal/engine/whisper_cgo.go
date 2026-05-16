package engine

/*
#cgo CFLAGS: -I../../third_party/whisper.cpp/include -I../../third_party/whisper.cpp/ggml/include
#include <whisper.h>
#include <stdlib.h>
*/
import "C"

import (
	"unsafe"

	whisper "github.com/ggerganov/whisper.cpp/bindings/go"
)

func whisperLangID(language string) int {
	cLanguage := C.CString(language)
	defer C.free(unsafe.Pointer(cLanguage))

	return int(C.whisper_lang_id(cLanguage))
}

func setInitialPrompt(params *whisper.Params, prompt string) func() {
	if prompt == "" {
		return nil
	}

	cPrompt := C.CString(prompt)
	cParams := (*C.struct_whisper_full_params)(unsafe.Pointer(params))
	cParams.initial_prompt = cPrompt

	freed := false
	return func() {
		if freed {
			return
		}
		if cParams.initial_prompt == cPrompt {
			cParams.initial_prompt = nil
		}
		C.free(unsafe.Pointer(cPrompt))
		freed = true
	}
}
