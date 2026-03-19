.PHONY: lint fmt fmt-check test test-cov test-race test-cover test-cover-html build run clean docker-build docker-up docker-down ci-lint ci-test migrate-up migrate-down

export CGO_ENABLED=0

build:
	go build -ldflags="-s -w" -o $(BUILD_OUT) ./cmd/server

run: build
	$(BINARY)

clean:
	docker compose down -v --remove-orphans 2>$(DEVNULL) || exit 0
	$(CLEANBIN)
	@$(CLEANFILES)

ifeq ($(OS),Windows_NT)
BUILD_OUT = bin/server.exe
BINARY = ./bin/server.exe
DEVNULL = nul
CLEANBIN = @if exist bin rmdir /s /q bin
CLEANFILES = @if exist coverage.out del /q coverage.out & if exist coverage.html del /q coverage.html & if exist coverage-cobertura.xml del /q coverage-cobertura.xml
else
BUILD_OUT = bin/server
BINARY = ./bin/server
DEVNULL = /dev/null
CLEANBIN = rm -rf bin
CLEANFILES = rm -f coverage.out coverage.html coverage-cobertura.xml
endif

lint:
	golangci-lint run ./... --timeout=5m

fmt:
	go run mvdan.cc/gofumpt@latest -w .

fmt-check:
	@go run mvdan.cc/gofumpt@latest -l . && echo Format OK

test:
	go test ./... -v -count=1

test-cov:
	@echo "=== Tests with coverage (per package) ==="
	go test ./internal/config ./internal/domain ./internal/handler ./internal/middleware ./internal/usecase ./pkg/hasher \
		-cover -count=1
	@echo ""
	@echo "Full report: make test-cover  |  HTML: make test-cover-html"

test-race:
	@go test ./... -v -race -count=1 || go test ./... -v -count=1

test-cover:
	go test ./internal/config ./internal/domain ./internal/handler ./internal/middleware ./internal/usecase ./pkg/hasher \
		-coverprofile=coverage.out -covermode=atomic \
		-coverpkg=./internal/config,./internal/domain,./internal/handler,./internal/middleware,./internal/usecase,./pkg/hasher
	@echo ""
	@echo "=== Coverage by function ==="
	@go tool cover -func coverage.out
	@echo ""
	@echo "Report: coverage.out | HTML: make test-cover-html"

test-cover-html: test-cover
	go tool cover -html=coverage.out -o coverage.html
	@echo Report: coverage.html


docker-build:
	docker build -t lotty:latest .
	@echo "📦 Image size:"
	@docker images lotty:latest --format "{{.Size}}"

docker-up:
	docker compose up -d

docker-down:
	docker compose down


ci-lint: lint fmt-check

ci-test: test-cover


DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/lotty?sslmode=disable

migrate-up:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.1 -path internal/migrate/migrations -database "$(DATABASE_URL)" up

migrate-down:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.19.1 -path internal/migrate/migrations -database "$(DATABASE_URL)" down
