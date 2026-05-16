#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
WHISPER_DIR="$ROOT_DIR/third_party/whisper.cpp"

if [[ ! -d "$WHISPER_DIR/.git" ]]; then
  echo "third_party/whisper.cpp is missing"
  echo "Run: git submodule add https://github.com/ggml-org/whisper.cpp third_party/whisper.cpp"
  exit 1
fi

make -C "$WHISPER_DIR/bindings/go" whisper
