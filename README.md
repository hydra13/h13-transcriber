# H13Transcriber

H13Transcriber - desktop-приложение для локальной транскрипции интервью из `mp3` и `wav`. Приложение собрано на Wails, Go и React/TypeScript: backend декодирует аудио, управляет моделями whisper.cpp и экспортирует Markdown, frontend показывает выбор файла, каталог моделей, прогресс задач и редактор сегментов.

MVP работает без облачных API. Модели скачиваются локально в директорию приложения, транскрипция выполняется через Go/cgo binding whisper.cpp, а экспорт Markdown проходит через нативный диалог сохранения.

## Development

Установите Wails CLI и инициализируйте submodule:

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
export PATH="$PATH:$(go env GOPATH)/bin"
git submodule update --init --recursive
```

Перед первым запуском установите зависимости frontend и соберите whisper.cpp:

```bash
npm --prefix frontend install
make build-whisper
```

Основные команды:

```bash
make doctor              # проверка Wails toolchain
make build-whisper       # сборка libwhisper.a для Go binding
make test-go             # Go tests с нужным окружением для libwhisper
make test-frontend       # frontend build/typecheck
make test                # build-whisper + frontend + Go tests
npm --prefix frontend run build
make build               # production build Wails-приложения
make dev                 # локальный Wails dev-режим
```

Команды Wails и Go, которые компилируют backend, должны видеть include/library пути `whisper.cpp`. Обычно используйте `make dev`, `make build`, `make test-go` или полный `make test`: они запускают Wails/Go через `scripts/with-whisper-env.sh`.

Если нужно выполнить raw-команду вручную, запускайте её через wrapper:

```bash
./scripts/with-whisper-env.sh wails dev
./scripts/with-whisper-env.sh go test ./...
```

Для прямого `wails dev` без wrapper можно использовать `direnv`: после `direnv allow` файл `.envrc` будет автоматически экспортировать нужные переменные в каталоге проекта.

## CLI input

Собранное приложение принимает входной аудиофайл через флаг `-i`:

```bash
./build/bin/H13Transcriber -i ~/interviews/candidate.mp3
```

Если путь валиден и формат поддерживается, приложение стартует уже с выбранным файлом. Если путь невалиден, окно откроется в обычном режиме, а ошибка будет показана в UI.
