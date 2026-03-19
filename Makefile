.PHONY: build test lint vet

GOBIN := $(shell go env GOBIN)
GOPATH := $(shell go env GOPATH)

ifeq ($(strip $(GOBIN)),)
GOLANGCI_LINT := $(GOPATH)/bin/golangci-lint
else
GOLANGCI_LINT := $(GOBIN)/golangci-lint
endif

build:
	go build ./...

test:
	go test ./... -cover

lint:
	$(GOLANGCI_LINT) run

vet:
	go vet ./...
