GO := go
BINDIR := bin
VERSION := $(shell scripts/version.sh)
REVISION := $(shell scripts/revision.sh)

all:
	$(GO) build -o $(BINDIR) -ldflags="-s -w -X 'github.com/pietro-a/etgsearch/pkg/version.Version=$(VERSION)' -X 'github.com/pietro-a/etgsearch/pkg/version.Revision=$(REVISION)'" ./...

clean:
	$(GO) clean ./...
	rm -f $(BINDIR)/*

.PHONY: all clean