#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# shellcheck source=scripts/export-whisper-env.sh
source "$ROOT_DIR/scripts/export-whisper-env.sh"

WHISPER_DIR="$WHISPER_ROOT"
WHISPER_LIB="$WHISPER_DIR/build_go/src/libwhisper.a"

if [[ ! -d "$WHISPER_DIR/bindings/go" ]] || ! git -C "$WHISPER_DIR" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
	echo "third_party/whisper.cpp is missing"
	echo "Run: git submodule update --init --recursive"
	exit 1
fi

make -C "$WHISPER_DIR/bindings/go" whisper

if [[ ! -f "$WHISPER_LIB" ]]; then
  echo "whisper.cpp build did not produce expected artifact:"
  echo "  $WHISPER_LIB"
  echo "The Go binding expects libwhisper.a under third_party/whisper.cpp/build_go/src."
  exit 1
fi
