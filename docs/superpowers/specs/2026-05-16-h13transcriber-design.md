# H13Transcriber: дизайн приложения

Дата: 2026-05-16

## Контекст

H13Transcriber — десктопное приложение для многократной локальной транскрипции аудиофайлов интервью. Целевая платформа первой версии — macOS, с архитектурой без жёсткой привязки к macOS, чтобы позже добавить Linux и Windows.

Технологический стек:

- Wails + Go для desktop/backend-слоя.
- React + TypeScript для интерфейса.
- Animate UI для UI-компонентов и анимаций.
- whisper.cpp через официальный Go/cgo binding для локальной транскрипции.

Главный пользовательский сценарий: открыть `mp3` или `wav`, выбрать локальную модель, получить текст, проверить и поправить результат в приложении, при необходимости перетранскрибировать другой моделью, затем экспортировать Markdown-файл.

## Цели MVP

- Поддержать входные файлы `mp3` и `wav`.
- Поддержать три способа открытия файла:
  - drag-and-drop в окно приложения;
  - выбор файла по кнопке;
  - запуск приложения с флагом `-i /path/to/audio.mp3`.
- Использовать локальные Whisper-модели без облачных API.
- Скачивать модели из приложения и показывать прогресс загрузки.
- Транскрибировать через native whisper.cpp binding, без запуска `whisper.cpp` CLI как внешней команды.
- Показывать результат как редактируемый набор сегментов с таймкодами.
- Позволить повторить транскрипцию того же источника другой моделью.
- Экспортировать отредактированный результат в Markdown.

## Не входит в MVP

- Разделение по спикерам.
- Parakeet/FluidAudio в интерфейсе.
- Запись с микрофона, диктовка, глобальные хоткеи.
- Облачная транскрипция.
- Синхронизация проектов между устройствами.
- Субтитры SRT/VTT.

## Архитектурные решения

Мы переиспользуем архитектурные идеи OpenSuperWhisper, но переносим их на стек Wails/Go:

- общий интерфейс движка транскрипции;
- менеджер моделей с каталогом, локальной директорией и прогрессом загрузки;
- загрузка модели один раз и переиспользование контекста для повторных транскрипций;
- прогресс транскрипции через callback whisper.cpp;
- очередь/состояние текущей задачи;
- повторная транскрипция исходного файла другой моделью.

Техническое отличие: OpenSuperWhisper реализует Swift wrapper вокруг C API whisper.cpp и использует AVFoundation для декодирования аудио. H13Transcriber использует официальный Go binding `ggml-org/whisper.cpp/bindings/go/pkg/whisper`, а аудиодекодирование прячет за Go-интерфейсом `AudioDecoder`.

## Компоненты

### Frontend

React-приложение строится как рабочая поверхность, а не как landing page.

Основные зоны:

- верхняя панель: текущий файл, модель, статус задачи, кнопки выбора файла и экспорта;
- зона импорта: drag-and-drop состояние, подсказка до выбора файла;
- список моделей: локальный статус, кнопка скачивания, прогресс, выбор модели;
- редактор результата: сегменты `[start -> end] text`, редактируемый текст каждого сегмента;
- панель действий: `Transcribe`, `Cancel`, `Try another model`, `Export Markdown`.

Animate UI используется для кнопок, progress bar, modal/dialog, tabs/segmented controls, scroll area и аккуратных transitions. Если конкретный компонент Animate UI требует локальной адаптации, компонент копируется в проект и остаётся редактируемым.

### Backend Wails

Go-слой предоставляет frontend-методы:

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

Прогресс загрузки и транскрипции отправляется в UI через Wails events. `Transcribe` сразу возвращает `jobID`, а terminal events `transcription-complete`, `transcription-error` и `transcription-canceled` обновляют редактор без polling-циклов.

### TranscriptionEngine

Интерфейс движка:

```go
type TranscriptionEngine interface {
    ID() string
    LoadModel(ctx context.Context, model ModelInfo) error
    Transcribe(ctx context.Context, input PCMInput, options TranscriptionOptions, progress func(ProgressEvent)) (Transcript, error)
    Close() error
}
```

В MVP есть только `WhisperEngine`, но интерфейс не содержит Whisper-специфичных типов. Это позволит позже добавить Parakeet или другой локальный движок отдельной итерацией, не меняя UI-поток.

### AudioDecoder

`AudioDecoder` принимает путь к файлу и отдаёт `PCMInput`: mono, `float32`, 16 kHz. В MVP поддерживаются `mp3` и `wav`.

Поведение:

- валидировать существование файла и расширение;
- декодировать `wav` и `mp3`;
- приводить к mono;
- ресемплировать в 16 kHz;
- возвращать длительность, sample rate и диагностические ошибки.

Декодер изолирован интерфейсом, чтобы при необходимости заменить pure-Go реализацию на платформенный backend или ffmpeg fallback без изменения `WhisperEngine`.

### ModelManager

Модели хранятся в пользовательской директории приложения:

- macOS: `~/Library/Application Support/H13Transcriber/models`
- Linux: `~/.local/share/H13Transcriber/models`
- Windows: `%AppData%\\H13Transcriber\\models`

Начальный каталог моделей использует multilingual `large-v3-turbo` из whisper.cpp в трёх quantization-профилях:

- `Whisper Large v3 Turbo Q5`: `ggml-large-v3-turbo-q5_0.bin`, рекомендуемый быстрый старт;
- `Whisper Large v3 Turbo Q8`: `ggml-large-v3-turbo-q8_0.bin`, более точный quantized-вариант;
- `Whisper Large v3 Turbo`: `ggml-large-v3-turbo.bin`, полный Turbo-профиль без квантизации.

Для интервью на русском не используем `tiny.en` как дефолтную модель. Пользователь должен явно скачать одну из мультиязычных моделей.

Загрузка модели:

- HTTP-загрузка с прогрессом по `Content-Length`;
- линейный индикатор прогресса, если размер известен;
- круговой или неопределённый индикатор прогресса, если сервер не отдаёт размер;
- отмена загрузки;
- атомарное сохранение через временный файл и rename;
- проверка наличия модели перед повторной загрузкой.

### TranscriptSession

Сессия хранится как JSON в директории приложения:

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

Поле `Speaker` есть для будущего расширения, но в MVP не отображается и не заполняется.

## Поток данных

1. Пользователь открывает файл через drag-and-drop, кнопку или `-i`.
2. Backend нормализует путь и создаёт `AudioSource`.
3. UI показывает источник и предлагает выбрать или скачать модель.
4. `ModelManager` скачивает модель при необходимости и сообщает прогресс.
5. `WhisperEngine` загружает выбранную модель.
6. `AudioDecoder` декодирует файл в `PCMInput`.
7. `WhisperEngine` вызывает whisper.cpp binding и отдаёт прогресс.
8. Backend собирает `TranscriptSegment` с таймкодами.
9. UI показывает редактируемый результат.
10. Пользователь правит текст или запускает повторную транскрипцию другой моделью.
11. Export передаёт отредактированную сессию в backend, backend открывает нативный save dialog и записывает Markdown-файл.

## Markdown export

Файл экспортируется только после просмотра результата. Формат:

```md
# interview.mp3

Created: 2026-05-16 08:20
Source: interview.mp3
Model: Whisper Large v3 Turbo Q8
Engine: whisper.cpp

## Transcript

[00:00:02 - 00:00:08] Пример текста.
[00:00:09 - 00:00:16] Следующий сегмент.
```

Дата создания — дата экспорта Markdown-файла, а не дата исходного аудио.

## CLI input

Флаг `-i` обрабатывается до запуска Wails runtime. Если путь валиден, приложение стартует уже с выбранным `AudioSource`. Если путь невалиден, приложение открывается в обычном режиме и показывает ошибку в UI.

Пример:

```bash
H13Transcriber -i ~/interviews/candidate.mp3
```

## Ошибки и состояния

UI должен явно показывать:

- модель не выбрана;
- модель ещё не скачана;
- ошибка загрузки модели;
- неподдерживаемый формат файла;
- ошибка декодирования;
- ошибка инициализации whisper.cpp;
- транскрипция отменена;
- речь не найдена;
- исходный файл был удалён перед повторной транскрипцией.

Отмена загрузки и транскрипции не считается ошибкой пользователя.

## Тестирование

Backend:

- unit-тесты `ModelManager`: пути, статусы, атомарное сохранение, повторная загрузка;
- unit-тесты Markdown export;
- unit-тесты `TranscriptSession` и сохранения JSON;
- unit-тесты `AudioDecoder` на коротких `wav`/`mp3` fixtures;
- тест `WhisperEngine` через fake engine в обычном CI;
- интеграционный тест с реальной tiny/малой моделью как opt-in, чтобы не раздувать CI.

Frontend:

- тесты основных состояний: пустой экран, выбран файл, идёт загрузка модели, идёт транскрипция, результат готов;
- тесты редактирования сегментов и доступности кнопки экспорта;
- визуальная проверка через браузер на desktop и узком viewport.

Ручная проверка:

- открыть файл через drag-and-drop;
- открыть файл через кнопку;
- открыть файл через `-i`;
- скачать модель с видимым прогрессом;
- транскрибировать короткий файл;
- исправить сегмент;
- экспортировать Markdown.

## Риски

- Сборка cgo + whisper.cpp сложнее, чем CLI-подход. Это компенсируется тем, что официальный Go binding уже существует и соответствует выбранной архитектуре.
- Аудиодекодирование `mp3` в pure-Go может потребовать настройки качества и ресемплинга. Изоляция `AudioDecoder` позволит заменить реализацию без переписывания движка.
- Большие модели занимают сотни мегабайт и требуют понятного UI прогресса и отмены.
- Wails CLI не установлен в текущем окружении, поэтому первый шаг реализации должен включать установку и проверку Wails toolchain.

## Источники

- OpenSuperWhisper: https://github.com/Starmel/OpenSuperWhisper
- OpenSuperWhisper `TranscriptionEngine`: https://github.com/Starmel/OpenSuperWhisper/blob/main/OpenSuperWhisper/Engines/TranscriptionEngine.swift
- OpenSuperWhisper `WhisperEngine`: https://github.com/Starmel/OpenSuperWhisper/blob/main/OpenSuperWhisper/Engines/WhisperEngine.swift
- OpenSuperWhisper `WhisperModelManager`: https://github.com/Starmel/OpenSuperWhisper/blob/main/OpenSuperWhisper/WhisperModelManager.swift
- whisper.cpp Go bindings: https://github.com/ggml-org/whisper.cpp/tree/master/bindings/go
- Wails React template docs: https://wails.io/docs/gettingstarted/firstproject
- Animate UI docs: https://animate-ui.com/docs/troubleshooting
