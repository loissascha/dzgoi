HOST_OS := $(shell go env GOHOSTOS)
OS := $(HOST_OS)
GOARCH ?= $(shell go env GOHOSTARCH)
CGO_ENABLED ?= 0
export GOARCH CGO_ENABLED
OUT ?= bin

RUN_TARGETS := run run-sdl3 run-linux run-wayland run-linux-sdl3 run-mac run-mac-native run-mac-sdl3
BUILD_TARGETS := $(RUN_TARGETS:run%=build%)
TAGS = $(if $(BACKEND),-tags $(BACKEND))

.PHONY: $(RUN_TARGETS) $(BUILD_TARGETS) build-all help

run-linux build-linux run-wayland build-wayland run-linux-sdl3 build-linux-sdl3: OS := linux
run-mac build-mac run-mac-native build-mac-native run-mac-sdl3 build-mac-sdl3: OS := darwin

run-mac build-mac: BACKEND := goicocoa
run-wayland build-wayland: BACKEND := goiwayland
run-sdl3 build-sdl3 run-linux-sdl3 build-linux-sdl3 run-mac-sdl3 build-mac-sdl3: BACKEND := sdl3

$(RUN_TARGETS):
	@if [ "$(OS)" != "$(HOST_OS)" ]; then echo "$@ requires $(OS); use $(subst run,build,$@) to cross-compile."; exit 1; fi
	GOOS=$(OS) go run $(TAGS) .

$(BUILD_TARGETS):
	GOOS=$(OS) go build $(TAGS) -o $(OUT)/dzgoi-$(OS)-$(GOARCH)-$(or $(BACKEND),native) .

build-all: build-linux build-wayland build-linux-sdl3 build-mac-native build-mac build-mac-sdl3

help:
	@echo "Use run on the matching OS or build to cross-compile:"
	@echo "          GoGPU              Cocoa/Wayland            SDL3 (needs SDL 3.4)"
	@echo "Host      run/build          -                        run-sdl3/build-sdl3"
	@echo "Linux     run-linux          run-wayland              run-linux-sdl3"
	@echo "          build-linux        build-wayland            build-linux-sdl3"
	@echo "macOS     run-mac-native     run-mac                  run-mac-sdl3"
	@echo "          build-mac-native   build-mac                build-mac-sdl3"
	@echo "build-all builds all six variants in $(OUT)/ for $(GOARCH)."
	@echo "Example: make build-all GOARCH=amd64"
