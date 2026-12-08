BINDIR := bin
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "0.1.0-dev")
LDFLAGS := -ldflags "-X main.version=$(VERSION)"
CGO_ENABLED := 1

.PHONY: all build test clean install lint lint-fix fmt

all: build

build:
	CGO_ENABLED=$(CGO_ENABLED) go build $(LDFLAGS) -o $(BINDIR)/go2timeline ./cmd/go2timeline
	CGO_ENABLED=$(CGO_ENABLED) go build $(LDFLAGS) -o $(BINDIR)/go2sort ./cmd/go2sort
	CGO_ENABLED=$(CGO_ENABLED) go build $(LDFLAGS) -o $(BINDIR)/go2info ./cmd/go2info

test:
	go test -race ./...

clean:
	rm -rf $(BINDIR)

install:
	CGO_ENABLED=$(CGO_ENABLED) go install $(LDFLAGS) ./cmd/go2timeline
	CGO_ENABLED=$(CGO_ENABLED) go install $(LDFLAGS) ./cmd/go2sort
	CGO_ENABLED=$(CGO_ENABLED) go install $(LDFLAGS) ./cmd/go2info

lint:
	golangci-lint run ./...

lint-fix:
	golangci-lint run --fix ./...

fmt:
	golangci-lint fmt ./...
