#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# shellcheck source=scripts/export-whisper-env.sh
source "$ROOT_DIR/scripts/export-whisper-env.sh"

if [[ $# -eq 0 ]]; then
	echo "Usage: $0 <command> [args...]" >&2
	exit 64
fi

exec "$@"
