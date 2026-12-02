-include .env
export

WEB_DIR  := web
WEB_OUT  := $(WEB_DIR)/.output/public
DIST_DIR := internal/webui/dist
BIN      := bin/api
WEB_PORT ?= 3000

.DEFAULT_GOAL := help

.PHONY: help dev run-server run-client \
        web-install build-web build-go build start \
        vet test clean \
        migrate-up migrate-down migrate-status migrate-new

help:
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  %-16s %s\n", $$1, $$2}'

run-server:
	go run ./cmd/api

run-client:
	cd $(WEB_DIR) && PORT=$(WEB_PORT) pnpm run dev

build-web:
	cd $(WEB_DIR) && pnpm run generate
	@mkdir -p $(DIST_DIR)
	find $(DIST_DIR) -mindepth 1 ! -name .gitkeep -delete
	cp -r $(WEB_OUT)/. $(DIST_DIR)/

build-go:
	@mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/api

migrate-up:
	goose up

migrate-down:
	goose down

migrate-status:
	goose status

migrate-new:
	@test -n "$(name)" || (echo "usage: make migrate-new name=<nama>" && exit 1)
	goose -s create $(name) sql
