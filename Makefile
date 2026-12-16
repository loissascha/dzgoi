HOST_OS := $(shell go env GOHOSTOS)
OS := $(HOST_OS)
GOARCH ?= $(shell go env GOHOSTARCH)
CGO_ENABLED ?= 0
export GOARCH CGO_ENABLED
OUT ?= bin
VERSION := $(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

RUN_TARGETS := run run-sdl3 run-linux run-wayland run-linux-sdl3 run-mac run-mac-native run-mac-sdl3
BUILD_TARGETS := $(RUN_TARGETS:run%=build%)
RELEASE_TARGETS := release-patch release-minor release-major
TAGS = $(if $(BACKEND),-tags $(BACKEND))

.PHONY: $(RUN_TARGETS) $(BUILD_TARGETS) $(RELEASE_TARGETS) build-all version help

run-linux build-linux run-wayland build-wayland run-linux-sdl3 build-linux-sdl3: OS := linux
run-mac build-mac run-mac-native build-mac-native run-mac-sdl3 build-mac-sdl3: OS := darwin

run-mac build-mac: BACKEND := goicocoa
run-wayland build-wayland: BACKEND := goiwayland
run-sdl3 build-sdl3 run-linux-sdl3 build-linux-sdl3 run-mac-sdl3 build-mac-sdl3: BACKEND := sdl3

$(RUN_TARGETS):
	@if [ "$(OS)" != "$(HOST_OS)" ]; then echo "$@ requires $(OS); use $(subst run,build,$@) to cross-compile."; exit 1; fi
	GOOS=$(OS) go run $(TAGS) -ldflags "$(LDFLAGS)" .

$(BUILD_TARGETS):
	GOOS=$(OS) go build $(TAGS) -ldflags "$(LDFLAGS)" -o $(OUT)/dzgoi-$(OS)-$(GOARCH)-$(or $(BACKEND),native) .

build-all: build-linux build-wayland build-linux-sdl3 build-mac-native build-mac build-mac-sdl3

version:
	@echo "$(VERSION)"

$(RELEASE_TARGETS):
	@set -eu; \
	changes=$$(git status --porcelain); \
	if [ -n "$$changes" ]; then \
		echo "Commit or stash your changes before releasing." >&2; exit 1; \
	fi; \
	git fetch origin --tags; \
	latest=$$(git tag --sort=-version:refname | grep -Ex 'v(0|[1-9][0-9]*)(\.(0|[1-9][0-9]*)){2}' | head -n 1); \
	latest=$${latest:-v0.0.0}; \
	IFS=.; set -- $${latest#v}; \
	case "$@" in \
		release-patch) next=v$$1.$$2.$$(( $$3 + 1 )) ;; \
		release-minor) next=v$$1.$$(( $$2 + 1 )).0 ;; \
		release-major) next=v$$(( $$1 + 1 )).0.0 ;; \
	esac; \
	echo "Tagging HEAD: $$latest -> $$next"; \
	git tag -a "$$next" -m "Release $$next"; \
	git push origin "refs/tags/$$next"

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
	@echo "version prints the Git version embedded by run and build targets."
	@echo "release-patch, release-minor, release-major bump the latest stable tag"
	@echo "(starting from v0.0.0), tag HEAD and push the new tag to origin."
