# Commands for local development. Run them from the repository root.
# Backend targets (DIP-27): build, run, run-worker, test, lint.
# Migration targets (DIP-28): migrate-up, migrate-down, migrate-down-all, migrate-create.

BACKEND := backend
MIGRATIONS := $(BACKEND)/migrations

# Local settings are read from .env if it exists (copy .env.example; .env is never committed).
ifneq (,$(wildcard .env))
include .env
export
endif

.PHONY: build run run-worker test lint migrate-up migrate-down migrate-down-all migrate-create

# Address of the database for the migration tool, built from the POSTGRES_* variables of .env.
DATABASE_URL = postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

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

# Migrations use the golang-migrate CLI, installed once with:
#   go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

## migrate-up: apply all new migrations
migrate-up:
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" up

## migrate-down: roll back the last migration
migrate-down:
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" down 1

## migrate-down-all: roll back all migrations (the database becomes empty)
migrate-down-all:
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" down -all

## migrate-create: create an empty pair of migration files, e.g. make migrate-create name=create_courses
migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create name=<name>"; exit 1; fi
	migrate create -ext sql -dir $(MIGRATIONS) -seq -digits 6 $(name)
