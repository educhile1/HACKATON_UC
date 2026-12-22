SHELL := /bin/sh
.PHONY: help certs sqlc tidy up down migrate migrate-status test build-prod verify-binary security-check

GO_IMAGE := golang:1.27.5-trixie
SQLC_IMAGE := sqlc/sqlc:1.31.1

help:
	@echo "Targets: certs | sqlc | tidy | up | down | migrate | migrate-status | test | build-prod | verify-binary | security-check"

certs:
	./scripts/gen-dev-certs.sh

sqlc:
	docker run --rm -v "$(PWD):/src" -w /src $(SQLC_IMAGE) generate

tidy:
	docker run --rm -v "$(PWD):/src" -w /src $(GO_IMAGE) sh -c "go mod tidy && go mod verify"
	docker run --rm -v "$(PWD):/src" -w /src/tools/migrator $(GO_IMAGE) sh -c "go mod tidy && go mod verify"

up: certs
	docker compose up -d --build postgres api

down:
	docker compose down

migrate:
	docker compose --profile migrate run --rm migrator up

migrate-status:
	docker compose --profile migrate run --rm migrator status

test:
	docker run --rm -v "$(PWD):/src" -w /src $(GO_IMAGE) go test -race -v ./...

build-prod:
	docker build --target api -t hackaton-uc-api:prod .
	docker build --target migrator -t hackaton-uc-migrator:prod .

verify-binary: build-prod
	docker run --rm --entrypoint /bin/sh -v "$(PWD):/src" -w /src $(GO_IMAGE) sh -c \
		"CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags='-s -w' -o /tmp/api ./cmd/api && go version -m /tmp/api | head -n 20"

security-check:
	./scripts/verify-security.sh
