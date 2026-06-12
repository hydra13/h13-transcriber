.PHONY: doctor dev test test-env test-go test-frontend frontend-install build build-whisper

WITH_WHISPER_ENV := ./scripts/with-whisper-env.sh

doctor:
	$(WITH_WHISPER_ENV) wails doctor

dev: build-whisper
	$(WITH_WHISPER_ENV) wails dev

test: test-env build-whisper test-frontend test-go

test-env:
	bash tests/with-whisper-env.test.sh

test-go: build-whisper
	$(WITH_WHISPER_ENV) go test ./...

frontend-install:
	cd frontend && npm ci

test-frontend:
	if [ ! -d frontend/node_modules ]; then $(MAKE) frontend-install; fi
	cd frontend && npm run build

build-whisper:
	./scripts/build-whisper.sh

build: build-whisper
	$(WITH_WHISPER_ENV) wails build
