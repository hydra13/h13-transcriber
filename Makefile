.PHONY: doctor dev test test-go test-frontend frontend-install build build-whisper

export PATH := $(PATH):$(shell go env GOPATH)/bin
export WHISPER_ROOT := $(CURDIR)/third_party/whisper.cpp
export WHISPER_GO_DIR := $(WHISPER_ROOT)/bindings/go
export C_INCLUDE_PATH := $(WHISPER_ROOT)/include:$(WHISPER_ROOT)/ggml/include
export LIBRARY_PATH := $(WHISPER_ROOT)/build_go/src:$(WHISPER_ROOT)/build_go/ggml/src

ifeq ($(shell uname -s),Darwin)
export LIBRARY_PATH := $(LIBRARY_PATH):$(WHISPER_ROOT)/build_go/ggml/src/ggml-blas:$(WHISPER_ROOT)/build_go/ggml/src/ggml-metal
export GGML_METAL_PATH_RESOURCES := $(WHISPER_ROOT)
export CGO_LDFLAGS := -framework Foundation -framework Metal -framework MetalKit -framework Accelerate -framework CoreGraphics -lggml-metal -lggml-blas
endif

doctor:
	wails doctor

dev:
	wails dev

test: test-go

test-go: build-whisper test-frontend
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
