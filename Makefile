GO := go
BINDIR := bin
VERSION := $(shell scripts/version.sh)
REVISION := $(shell scripts/revision.sh)

all: build

gen:
	$(GO) generate ./...

test: gen
	$(GO) test ./...

vet: gen
	$(GO) vet -race ./...

build: gen
	$(GO) build -o $(BINDIR) -ldflags="-s -w -X 'github.com/pietro-a/etgsearch/pkg/version.Version=$(VERSION)' -X 'github.com/pietro-a/etgsearch/pkg/version.Revision=$(REVISION)'" ./...

clean:
	$(GO) clean ./...
	rm -f $(BINDIR)/*

.PHONY: all gen test vet build clean
