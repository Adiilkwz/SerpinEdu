# Commands for local development. Run them from the repository root.
# Backend targets (DIP-27): build, run, run-worker, test, lint.

BACKEND := backend

# Local settings are read from .env if it exists (copy .env.example; .env is never committed).
ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: build run run-worker test lint

## build: compile the API and the worker into backend/bin/
build:
	cd $(BACKEND) && go build -o bin/api ./cmd/api && go build -o bin/worker ./cmd/worker

## run: start the API (needs a running PostgreSQL)
run:
	cd $(BACKEND) && go run ./cmd/api

## run-worker: start the worker (needs a running PostgreSQL)
run-worker:
	cd $(BACKEND) && go run ./cmd/worker

## test: run all backend tests
test:
	cd $(BACKEND) && go test ./...

## lint: check formatting with gofmt and run go vet (NFR-MNT-05)
lint:
	@cd $(BACKEND) && unformatted="$$(gofmt -l .)" && \
		if [ -n "$$unformatted" ]; then echo "Run gofmt on:"; echo "$$unformatted"; exit 1; fi
	cd $(BACKEND) && go vet ./...