package engine

/*
#cgo CFLAGS: -I../../third_party/whisper.cpp/include -I../../third_party/whisper.cpp/ggml/include
#include <whisper.h>
#include <stdint.h>
#include <stdlib.h>
#include <stdbool.h>

extern bool h13WhisperShouldAbort(uintptr_t handle);

static bool h13WhisperAbortCallback(void *data) {
	if (data == NULL) {
		return false;
	}
	return h13WhisperShouldAbort(*((uintptr_t *) data));
}

static uintptr_t *h13WhisperAllocAbortHandle(uintptr_t handle) {
	uintptr_t *data = (uintptr_t *) malloc(sizeof(uintptr_t));
	if (data != NULL) {
		*data = handle;
	}
	return data;
}

static void h13WhisperSetAbortCallback(struct whisper_full_params *params, uintptr_t *data) {
	params->abort_callback = h13WhisperAbortCallback;
	params->abort_callback_user_data = data;
}

static void h13WhisperClearAbortCallback(struct whisper_full_params *params, uintptr_t *data) {
	if (params->abort_callback_user_data == data) {
		params->abort_callback = NULL;
		params->abort_callback_user_data = NULL;
	}
}

static bool h13WhisperAbortCallbackShouldAbort(struct whisper_full_params *params) {
	if (params->abort_callback == NULL) {
		return false;
	}
	return params->abort_callback(params->abort_callback_user_data);
}
*/
import "C"

import (
	"context"
	"runtime/cgo"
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

func setAbortCallback(params *whisper.Params, ctx context.Context) func() {
	if ctx == nil {
		ctx = context.Background()
	}

	handle := cgo.NewHandle(ctx)
	data := C.h13WhisperAllocAbortHandle(C.uintptr_t(handle))
	if data == nil {
		handle.Delete()
		panic("allocate whisper abort callback user data")
	}

	cParams := (*C.struct_whisper_full_params)(unsafe.Pointer(params))
	C.h13WhisperSetAbortCallback(cParams, data)

	cleaned := false
	return func() {
		if cleaned {
			return
		}
		C.h13WhisperClearAbortCallback(cParams, data)
		C.free(unsafe.Pointer(data))
		handle.Delete()
		cleaned = true
	}
}

func abortCallbackShouldAbort(params *whisper.Params) bool {
	cParams := (*C.struct_whisper_full_params)(unsafe.Pointer(params))
	return bool(C.h13WhisperAbortCallbackShouldAbort(cParams))
}
