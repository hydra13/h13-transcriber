package engine

/*
#include <stdbool.h>
#include <stdint.h>
*/
import "C"

import (
	"context"
	"runtime/cgo"
)

//export h13WhisperShouldAbort
func h13WhisperShouldAbort(handle C.uintptr_t) C.bool {
	ctx, ok := cgo.Handle(handle).Value().(context.Context)
	return C.bool(ok && ctx.Err() != nil)
}
