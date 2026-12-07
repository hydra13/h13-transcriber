# H13Transcriber application design

May 16, 2026. This document records the design proposed for the first release.

## Context

H13Transcriber is a desktop app for transcribing recorded interviews locally. The first release targets macOS. Keeping platform-specific code behind interfaces leaves room for Linux and Windows versions later.

The proposed stack includes:

- Wails and Go for the desktop app and backend.
- React and TypeScript for the interface.
- Animate UI for components and animations.
- whisper.cpp and its official Go/cgo bindings for local transcription.

A user opens an MP3 or WAV recording, selects a local model, and transcribes the interview. They review and edit the transcript in the app, try another model if needed, and export the result as Markdown.

## MVP goals

- Accept MP3 and WAV files.
- Offer three ways to open a recording. Users can drop it onto the app window, choose it in a file dialog, or launch the app with `-i /path/to/audio.mp3`.
- Run Whisper models locally without a cloud API.
- Download models from the app and show download progress.
- Call whisper.cpp in process through its native bindings.
- Display the transcript as editable segments with timestamps.
- Allow users to transcribe the same recording again with a different model.
- Export the edited transcript to Markdown.

## Outside the MVP

- Speaker diarization.
- Parakeet or FluidAudio in the interface.
- Microphone recording, dictation, or global hotkeys.
- Cloud transcription.
- Project synchronization across devices.
- SRT or VTT subtitles.

## Architecture

The design adapts several ideas from OpenSuperWhisper to Wails and Go:

- A shared transcription engine interface.
- A model manager with a catalog, a local model directory, and download progress.
- Loading a model once and reusing its context across transcription jobs.
- A whisper.cpp callback that reports transcription progress.
- A job queue and a way to track the state of the current job.
- The option to run the original file through another model.

OpenSuperWhisper wraps the whisper.cpp C API in Swift and decodes audio with AVFoundation. The proposed Go implementation uses the official `ggml-org/whisper.cpp/bindings/go/pkg/whisper` binding and provides a separate `AudioDecoder` interface for audio decoding.

## Components

### Frontend

The React interface is a workspace for reviewing a recording and editing its transcript.

- The toolbar shows the current file, model, and job status and provides controls for choosing a recording and exporting the result.
- The import area accepts dropped files and explains how to open a recording when none is selected.
- The model list shows which models are on disk, lets users download or select a model, and displays download progress.
- The editor displays each segment as `[start -> end] text` and lets the user edit its text.
- The action panel provides **Transcribe**, **Cancel**, **Try another model**, and **Export Markdown**.

The proposed interface uses Animate UI for buttons, progress bars, dialogs, tabs or segmented controls, scroll areas, and transitions. Components that need customization can be copied into the project and edited there.

### Wails backend

The Go layer exposes these methods to the frontend:

- `ListModels() []ModelInfo`
- `DownloadModel(modelID string) error`
- `CancelModelDownload(modelID string)`
- `PickAudioFile() AudioSource`
- `OpenAudioFile(path string) AudioSource`
- `GetInitialInput() *AudioSource`
- `Transcribe(source AudioSource, model ModelInfo) TranscriptionJob`
- `CancelTranscription(jobID string)`
- `SaveTranscript(session TranscriptSession)`
- `ExportMarkdown(session TranscriptSession) string`

Wails events report download and transcription progress. `Transcribe` returns a `jobID` immediately. The editor updates when it receives `transcription-complete`, `transcription-error`, or `transcription-canceled`.

### TranscriptionEngine

```go
type TranscriptionEngine interface {
    ID() string
    LoadModel(ctx context.Context, model ModelInfo) error
    Transcribe(ctx context.Context, input PCMInput, options TranscriptionOptions, progress func(ProgressEvent)) (Transcript, error)
    Close() error
}
```

`WhisperEngine` is the only engine in the MVP. The interface uses engine-independent types so a future release can add Parakeet or another local engine while retaining the same UI workflow.

### AudioDecoder

`AudioDecoder` takes a file path and returns `PCMInput` containing mono, 16 kHz, `float32` samples. It supports MP3 and WAV in the MVP.

The decoder checks that the file exists and has a supported extension, decodes the audio, mixes the channels down to mono, and resamples at 16 kHz. It reports the duration and sample rate on success and provides a diagnostic error on failure.

The interface allows a platform-specific decoder or an FFmpeg fallback to replace the pure-Go implementation without changes to `WhisperEngine`.

### ModelManager

The proposed model directories are:

| Platform | Directory |
| --- | --- |
| macOS | `~/Library/Application Support/H13Transcriber/models` |
| Linux | `~/.local/share/H13Transcriber/models` |
| Windows | `%AppData%\H13Transcriber\models` |

The initial catalog calls for three variants of the multilingual whisper.cpp `large-v3-turbo` model:

| Model | File | Intended use |
| --- | --- | --- |
| Whisper Large v3 Turbo Q5 | `ggml-large-v3-turbo-q5_0.bin` | Recommended starting point for a quick first run. |
| Whisper Large v3 Turbo Q8 | `ggml-large-v3-turbo-q8_0.bin` | Higher-precision quantized model. |
| Whisper Large v3 Turbo | `ggml-large-v3-turbo.bin` | Full, unquantized Turbo model. |

For Russian interviews, users explicitly download one of the multilingual models. The English-only `tiny.en` model is unsuitable as the default.

The manager checks whether the model is already on disk before starting an HTTP download. When the server supplies `Content-Length`, the UI shows a progress bar. Otherwise it shows a spinner or another indeterminate indicator. Users can cancel a download. The manager writes to a temporary file and renames it atomically when the download completes.

### TranscriptSession

Sessions are stored as JSON in the application directory.

```go
type TranscriptSession struct {
    ID             string
    SourcePath     string
    SourceName     string
    CreatedAt      time.Time
    UpdatedAt      time.Time
    ModelID        string
    EngineID       string
    Original       []TranscriptSegment
    Edited         []TranscriptSegment
}

type TranscriptSegment struct {
    ID        string
    StartMS   int64
    EndMS     int64
    Text      string
    Speaker   string
}
```

The MVP reserves `Speaker` for future use and leaves it empty and hidden.

## Data flow

1. The user opens a file by dropping it onto the window, choosing it from the dialog, or passing `-i`.
2. The backend normalizes the path and creates an `AudioSource`.
3. The UI displays the source and prompts the user to choose or download a model.
4. If needed, `ModelManager` downloads the model and reports progress.
5. `WhisperEngine` loads the selected model.
6. `AudioDecoder` decodes the file into `PCMInput`.
7. `WhisperEngine` calls the whisper.cpp binding and reports progress.
8. The backend collects timestamped `TranscriptSegment` values.
9. The editor displays the transcript.
10. The user edits the text or transcribes the recording again with another model.
11. On export, the frontend sends the edited session to the backend. The backend opens a native save dialog and writes the Markdown file.

## Markdown export

After reviewing the transcript, the user can export a file in this format:

```md
# interview.mp3

Created: 2026-05-16 08:20
Source: interview.mp3
Model: Whisper Large v3 Turbo Q8
Engine: whisper.cpp

## Transcript

[00:00:02 - 00:00:08] Sample text.
[00:00:09 - 00:00:16] Next segment.
```

`Created` records the date and time of export.

## CLI input

The app parses `-i` before starting the Wails runtime. A valid path opens the app with the corresponding `AudioSource` selected. For an invalid path, the app opens normally and reports the error in the UI.

```bash
H13Transcriber -i ~/interviews/candidate.mp3
```

## Errors and states

The UI should tell the user when:

- They still need to select a model.
- The selected model needs to be downloaded.
- A model download fails.
- The file format is unsupported.
- Audio decoding fails.
- whisper.cpp fails to initialize.
- Transcription is canceled.
- The engine detects no speech.
- The source file has been removed since the previous transcription.

Cancellation is a normal outcome for both downloads and transcription jobs.

## Testing

### Backend

- Test model paths, status, atomic saves, and repeat downloads in `ModelManager`.
- Unit-test Markdown export.
- Test `TranscriptSession` and JSON persistence.
- Test `AudioDecoder` with short WAV and MP3 fixtures.
- Use a fake engine to test the transcription engine contract in routine CI runs.
- Make integration tests with a real tiny or small model opt-in to keep routine CI runs lightweight.

### Frontend

- Test the empty state, file selection, model download, transcription in progress, and the completed transcript.
- Test segment editing and when the export button becomes available.
- Inspect the layout in a browser at desktop and narrow viewport widths.

### Manual checks

1. Drop an audio file onto the window.
2. Open a file with the file picker.
3. Open a file with `-i`.
4. Download a model and check that progress is visible.
5. Transcribe a short recording.
6. Edit a segment.
7. Export the transcript to Markdown.

## Risks

- Linking whisper.cpp with cgo makes the build more complex than invoking a CLI. The official Go binding already provides the integration needed for this design.
- MP3 decoding and resampling in pure Go may need tuning. The `AudioDecoder` interface allows a different implementation if audio quality requires it.
- Large models occupy hundreds of megabytes. Users need visible download progress and a way to cancel.
- The Wails CLI was missing from the original development environment. The implementation plan therefore starts with installing and checking the toolchain.

## References

- [OpenSuperWhisper](https://github.com/Starmel/OpenSuperWhisper)
- [OpenSuperWhisper transcription engine interface](https://github.com/Starmel/OpenSuperWhisper/blob/main/OpenSuperWhisper/Engines/TranscriptionEngine.swift)
- [OpenSuperWhisper Whisper engine](https://github.com/Starmel/OpenSuperWhisper/blob/main/OpenSuperWhisper/Engines/WhisperEngine.swift)
- [OpenSuperWhisper Whisper model manager](https://github.com/Starmel/OpenSuperWhisper/blob/main/OpenSuperWhisper/WhisperModelManager.swift)
- [whisper.cpp Go bindings](https://github.com/ggml-org/whisper.cpp/tree/master/bindings/go)
- [Wails first project guide](https://wails.io/docs/gettingstarted/firstproject)
- [Animate UI troubleshooting guide](https://animate-ui.com/docs/troubleshooting)
