#!/usr/bin/env bash

_h13_script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
_h13_root_dir="$(cd "$_h13_script_dir/.." && pwd)"

export WHISPER_ROOT="$_h13_root_dir/third_party/whisper.cpp"
export WHISPER_GO_DIR="$WHISPER_ROOT/bindings/go"

if [[ ! -d "$WHISPER_GO_DIR" ]]; then
	echo "third_party/whisper.cpp is missing" >&2
	echo "Run: git submodule update --init --recursive" >&2
	return 1 2>/dev/null || exit 1
fi

_h13_prepend_path() {
	local name="$1"
	local value="$2"
	local current="${!name:-}"

	case ":$current:" in
		*":$value:"*) ;;
		*) export "$name=$value${current:+:$current}" ;;
	esac
}

_h13_append_path() {
	local name="$1"
	local value="$2"
	local current="${!name:-}"

	case ":$current:" in
		*":$value:"*) ;;
		*) export "$name=${current:+$current:}$value" ;;
	esac
}

_h13_gopath="$(go env GOPATH 2>/dev/null || true)"
if [[ -n "$_h13_gopath" ]]; then
	_h13_append_path PATH "$_h13_gopath/bin"
fi

_h13_include_path="$WHISPER_ROOT/include:$WHISPER_ROOT/ggml/include"
_h13_library_path="$WHISPER_ROOT/build_go/src:$WHISPER_ROOT/build_go/ggml/src"

if [[ "$(uname -s)" == "Darwin" ]]; then
	_h13_library_path="$_h13_library_path:$WHISPER_ROOT/build_go/ggml/src/ggml-blas:$WHISPER_ROOT/build_go/ggml/src/ggml-metal"
	export GGML_METAL_PATH_RESOURCES="$WHISPER_ROOT"

	_h13_darwin_ldflags="-framework Foundation -framework Metal -framework MetalKit -framework Accelerate -framework CoreGraphics"
	case " ${CGO_LDFLAGS:-} " in
		*" -framework Metal "*) ;;
		*) export CGO_LDFLAGS="$_h13_darwin_ldflags${CGO_LDFLAGS:+ $CGO_LDFLAGS}" ;;
	esac
fi

_h13_prepend_path C_INCLUDE_PATH "$_h13_include_path"
_h13_prepend_path OBJC_INCLUDE_PATH "$_h13_include_path"
_h13_prepend_path LIBRARY_PATH "$_h13_library_path"

unset -f _h13_prepend_path
unset -f _h13_append_path
unset _h13_script_dir _h13_root_dir _h13_gopath _h13_include_path _h13_library_path _h13_darwin_ldflags
