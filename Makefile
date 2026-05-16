.PHONY: doctor dev test test-go test-frontend frontend-install build build-whisper

export PATH := $(PATH):$(shell go env GOPATH)/bin
export WHISPER_GO_DIR := $(CURDIR)/third_party/whisper.cpp/bindings/go
export WHISPER_BUILD_DIR := $(WHISPER_GO_DIR)/build
export C_INCLUDE_PATH := $(WHISPER_GO_DIR)/../../include:$(WHISPER_GO_DIR)/../..
export LIBRARY_PATH := $(WHISPER_BUILD_DIR)

doctor:
	wails doctor

dev:
	wails dev

test: test-frontend test-go

test-go: test-frontend
	go test ./...

frontend-install:
	cd frontend && npm ci

test-frontend:
	if [ ! -d frontend/node_modules ]; then $(MAKE) frontend-install; fi
	cd frontend && npm run build

build-whisper:
	./scripts/build-whisper.sh

build: build-whisper
	wails build
