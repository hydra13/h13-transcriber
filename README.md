# H13Transcriber

H13Transcriber is a desktop app for transcribing MP3 and WAV interviews on your computer. Download a speech model once, review the transcript in a plain-text editor, and export it to Markdown with timestamps. Audio and transcripts stay on your machine.

![An English transcript open in the H13Transcriber text editor](docs/images/transcription.png)

## Transcribe an interview

1. Click **Choose file** to open an MP3 or WAV recording.
2. Click **Download** next to a model. If you have several models installed, use **Select** to choose one. Whisper Large v3 Turbo Q5 is the smallest model in the catalog.
3. Leave the language on **Detect automatically**, or choose the language of the recording. Click **Transcribe**.
4. Review or correct the transcript in a single text field. The editor hides timestamps. To try another model, select it and click **Transcribe** again.
5. Click **Export Markdown** and choose where to save the file.

If you export the transcript as transcribed, each segment has its own timestamp range. After any text edit, the export uses one range from the first segment's start to the last segment's end. The local session keeps the original segments in both cases.

## What this demonstrates

- **Local-first AI.** A Go audio decoder converts MP3 and WAV files to 16 kHz mono PCM. The backend passes those samples to whisper.cpp through cgo and reuses the loaded model across recordings.
- **Desktop integration.** A Wails app connects the Go backend to a React and TypeScript editor. The backend reports download and transcription progress through Wails events and opens native file dialogs for import and export.
- **Local storage and export.** The model manager downloads weights to a temporary file and moves them into place when the download finishes. The Go backend stores the original transcript and its edits in a local JSON session. The Markdown export includes the source filename, model, and engine.

On macOS, downloaded models and session files live under `~/Library/Application Support/H13Transcriber/`, in `models/` and `sessions/` respectively.

## Development on macOS

The macOS build requires Go 1.23 or later, Node.js with npm, CMake, and the Xcode Command Line Tools. Node.js 24 is compatible with the pinned frontend dependencies. From the repository root, initialize the pinned whisper.cpp submodule, install the Wails v2 CLI, and check the desktop toolchain.

```bash
git submodule update --init --recursive
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
export PATH="$PATH:$(go env GOPATH)/bin"
make doctor
```

Install the frontend dependencies, build the native library, and start the app.

```bash
make frontend-install
make build-whisper
make dev
```

### Tests and production build

| Command | What it runs |
| --- | --- |
| `make test` | Checks the build environment wrapper, builds whisper.cpp, type-checks and builds the frontend, and runs the Go tests. |
| `npm --prefix frontend test -- --run` | Runs the React component and utility tests once with Vitest. |
| `make test-frontend` | Type-checks the frontend with TypeScript and builds it with Vite. |
| `make test-go` | Builds the native whisper.cpp library and runs the Go tests. |
| `make build` | Creates a production Wails app under `build/bin/`. |

Standalone frontend builds use the Wails bindings checked into `frontend/wailsjs/`. Both `make dev` and `make build` regenerate JavaScript bindings and TypeScript definitions from the Go backend before building the app.

The first native build compiles whisper.cpp from source. Subsequent builds reuse its CMake build directory. The Make targets set the include and library paths for cgo through `scripts/with-whisper-env.sh`. To run Go or Wails directly after setup, use the same wrapper.

```bash
./scripts/with-whisper-env.sh wails dev
./scripts/with-whisper-env.sh go test ./...
```

If you use direnv, run `direnv allow` in the project directory to load the same environment from `.envrc`.

### Open a recording from the command line

Pass `-i` to the built executable to launch the editor with a recording selected. On macOS, the executable is inside the app bundle.

```bash
./build/bin/H13Transcriber.app/Contents/MacOS/H13Transcriber -i ~/interviews/candidate.mp3
```

For a standalone executable, use `./build/bin/H13Transcriber -i ~/interviews/candidate.mp3`. If the file is missing or its format is unsupported, the app opens and displays the error.
