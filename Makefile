ifneq (,$(wildcard ./.env))
	include .env
	export
endif

GOOSE=goose
MIGRATIONS_DIR=./migrations

API_PATH=./cmd/api

migration-create:
	$(GOOSE) -dir $(MIGRATIONS_DIR) create $(name) sql

migration-up:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" up

migration-down:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" down

migration-status:
	$(GOOSE) -dir $(MIGRATIONS_DIR) postgres "$(DATABASE_URL)" status

legacy-import:
	go run ./cmd/legacy-import

dev:
	go run $(API_PATH)

build:
	go test ./...
	GOOS=linux GOARCH=amd64 go build -o api $(API_PATH)