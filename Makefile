# Makefile of glasshouse. Without clang on the computer, generate uses the
# development image through tools/clang (podman).

VERSION ?= dev
LDFLAGS := -s -w -X github.com/scuq/glasshouse/internal/version.Version=$(VERSION)
CLANG ?= $(shell command -v clang || echo $(CURDIR)/tools/clang)
STRIP ?= $(shell command -v llvm-strip || echo $(CURDIR)/tools/llvm-strip)
ARCHES := amd64 arm64

.PHONY: all generate build test vet check debs clean

all: check build

generate:
	BPF2GO_CC=$(CLANG) BPF2GO_STRIP=$(STRIP) go generate ./internal/record

build:
	@for a in $(ARCHES); do \
		CGO_ENABLED=0 GOARCH=$$a go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$$a/glasshouse-hub ./cmd/glasshouse-hub && \
		CGO_ENABLED=0 GOARCH=$$a go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$$a/ghctl ./cmd/ghctl && \
		CGO_ENABLED=0 GOARCH=$$a go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$$a/connbench ./test/connbench || exit 1; \
	done

vet:
	go vet ./...

test:
	go test ./...

check: vet test

debs: build
	@for a in $(ARCHES); do packaging/deb/build.sh $(VERSION) $$a dist/$$a dist || exit 1; done

clean:
	rm -rf dist
