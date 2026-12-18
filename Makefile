HOST_OS := $(shell go env GOHOSTOS)
OS := $(HOST_OS)
GOARCH ?= $(shell go env GOHOSTARCH)
CGO_ENABLED ?= 0
export GOARCH CGO_ENABLED
OUT ?= bin
VERSION := $(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -X main.version=$(VERSION)

RUN_TARGETS := run run-sdl3 run-linux run-linux-sdl3 run-mac run-mac-sdl3 run-windows run-windows-sdl3
BUILD_TARGETS := $(RUN_TARGETS:run%=build%)
RELEASE_TARGETS := release-patch release-minor release-major
TAGS = $(if $(BACKEND),-tags $(BACKEND))

.PHONY: $(RUN_TARGETS) $(BUILD_TARGETS) $(RELEASE_TARGETS) build-all version help

run-linux build-linux run-linux-sdl3 build-linux-sdl3: OS := linux
run-mac build-mac run-mac-sdl3 build-mac-sdl3: OS := darwin
run-windows build-windows run-windows-sdl3 build-windows-sdl3: OS := windows

$(filter %-sdl3,$(RUN_TARGETS) $(BUILD_TARGETS)): BACKEND := sdl3

$(RUN_TARGETS):
	@if [ "$(OS)" != "$(HOST_OS)" ]; then echo "$@ requires $(OS); use $(subst run,build,$@) to cross-compile."; exit 1; fi
	GOOS=$(OS) go run $(TAGS) -ldflags "$(LDFLAGS)" .

$(BUILD_TARGETS):
	GOOS=$(OS) go build $(TAGS) -ldflags "$(LDFLAGS)" -o $(OUT)/dzgoi-$(OS)-$(GOARCH)$(if $(BACKEND),-$(BACKEND))$(if $(filter windows,$(OS)),.exe) .

build-all: build-linux build-mac $(if $(filter amd64,$(GOARCH)),build-windows)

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
	@echo "Host      run / build"
	@echo "Linux     run-linux / build-linux   (automatic Wayland or X11)"
	@echo "macOS     run-mac / build-mac       (Cocoa)"
	@echo "Windows   run-windows / build-windows (Win32, experimental)"
	@echo "Append -sdl3 to any of these targets for SDL3 (needs SDL 3.4)."
	@echo "build-all builds Linux and macOS for $(GOARCH), plus Windows for amd64, in $(OUT)/."
	@echo "Example: make build-all GOARCH=amd64"
	@echo "version prints the Git version embedded by run and build targets."
	@echo "release-patch, release-minor, release-major bump the latest stable tag"
	@echo "(starting from v0.0.0), tag HEAD and push the new tag to origin."
