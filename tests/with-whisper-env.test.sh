#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

output="$("$ROOT_DIR/scripts/with-whisper-env.sh" bash -c '
printf "WHISPER_ROOT=%s\n" "$WHISPER_ROOT"
printf "WHISPER_GO_DIR=%s\n" "$WHISPER_GO_DIR"
printf "C_INCLUDE_PATH=%s\n" "$C_INCLUDE_PATH"
printf "LIBRARY_PATH=%s\n" "$LIBRARY_PATH"
printf "GGML_METAL_PATH_RESOURCES=%s\n" "${GGML_METAL_PATH_RESOURCES:-}"
printf "CGO_LDFLAGS=%s\n" "${CGO_LDFLAGS:-}"
')"

assert_contains() {
	local needle="$1"
	if [[ "$output" != *"$needle"* ]]; then
		echo "Expected whisper env to contain: $needle"
		echo
		echo "$output"
		exit 1
	fi
}

whisper_root="$ROOT_DIR/third_party/whisper.cpp"

assert_contains "WHISPER_ROOT=$whisper_root"
assert_contains "WHISPER_GO_DIR=$whisper_root/bindings/go"
assert_contains "$whisper_root/include"
assert_contains "$whisper_root/ggml/include"
assert_contains "$whisper_root/build_go/src"
assert_contains "$whisper_root/build_go/ggml/src"

if [[ "$(uname -s)" == "Darwin" ]]; then
	assert_contains "$whisper_root/build_go/ggml/src/ggml-blas"
	assert_contains "$whisper_root/build_go/ggml/src/ggml-metal"
	assert_contains "GGML_METAL_PATH_RESOURCES=$whisper_root"
	assert_contains "-framework Metal"
	assert_contains "-framework Accelerate"
fi
