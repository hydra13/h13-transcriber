.PHONY: doctor dev test test-go test-frontend build build-whisper

export PATH := $(PATH):$(shell go env GOPATH)/bin
export WHISPER_GO_DIR := $(CURDIR)/third_party/whisper.cpp/bindings/go
export WHISPER_BUILD_DIR := $(WHISPER_GO_DIR)/build
export C_INCLUDE_PATH := $(WHISPER_GO_DIR)/../../include:$(WHISPER_GO_DIR)/../..
export LIBRARY_PATH := $(WHISPER_BUILD_DIR)

doctor:
	wails doctor

dev:
	wails dev

test: test-go test-frontend

test-go:
	go test ./...

test-frontend:
	cd frontend && npm test -- --run

build-whisper:
	./scripts/build-whisper.sh

build: build-whisper
	wails build
