#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WHISPER_DIR="$ROOT_DIR/third_party/whisper.cpp"
WHISPER_LIB="$WHISPER_DIR/build_go/src/libwhisper.a"
WHISPER_INCLUDE_PATH="$WHISPER_DIR/include:$WHISPER_DIR/ggml/include"

if [[ ! -d "$WHISPER_DIR/bindings/go" ]] || ! git -C "$WHISPER_DIR" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
	echo "third_party/whisper.cpp is missing"
	echo "Run: git submodule update --init --recursive"
	exit 1
fi

export C_INCLUDE_PATH="$WHISPER_INCLUDE_PATH${C_INCLUDE_PATH:+:$C_INCLUDE_PATH}"
export OBJC_INCLUDE_PATH="$WHISPER_INCLUDE_PATH${OBJC_INCLUDE_PATH:+:$OBJC_INCLUDE_PATH}"

make -C "$WHISPER_DIR/bindings/go" whisper

if [[ ! -f "$WHISPER_LIB" ]]; then
  echo "whisper.cpp build did not produce expected artifact:"
  echo "  $WHISPER_LIB"
  echo "The Go binding expects libwhisper.a under third_party/whisper.cpp/build_go/src."
  exit 1
fi
