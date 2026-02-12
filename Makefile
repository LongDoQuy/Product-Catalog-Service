SHELL := /bin/bash

SPANNER_EMULATOR_HOST ?= localhost:9010
SPANNER_PROJECT_ID ?= local-project
SPANNER_INSTANCE ?= product-catalog-instance
SPANNER_DATABASE_ID ?= product_catalog
SPANNER_DATABASE ?= projects/$(SPANNER_PROJECT_ID)/instances/$(SPANNER_INSTANCE)/databases/$(SPANNER_DATABASE_ID)

export SPANNER_EMULATOR_HOST
export SPANNER_PROJECT_ID
export SPANNER_INSTANCE
export SPANNER_DATABASE_ID
export SPANNER_DATABASE

.PHONY: migrate test run proto

migrate:
	go run ./cmd/migrate

test:
	go test ./... -count=1

run:
	go run ./cmd/server

proto:
	docker run --rm -v "$$(pwd):/workspace" -w /workspace bufbuild/buf:latest generate
