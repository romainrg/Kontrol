.PHONY: build test dev docker-build migrate lint clean fmt build-server build-agent build-cli test-coverage

BINARY_SERVER=bin/kontrol-server
BINARY_AGENT=bin/kontrol-agent
BINARY_CLI=bin/kontrol-compose
VERSION?=dev
LDFLAGS=-ldflags "-s -w -X main.version=$(VERSION)"

build: build-server build-agent build-cli

build-server:
	CGO_ENABLED=0 go build $(LDFLAGS) -o $(BINARY_SERVER) ./cmd/server

build-agent:
	CGO_ENABLED=0 go build $(LDFLAGS) -o $(BINARY_AGENT) ./cmd/agent

build-cli:
	CGO_ENABLED=0 go build $(LDFLAGS) -o $(BINARY_CLI) ./cmd/cli

test:
	go test -v -race -count=1 ./...

test-coverage:
	go test -v -race -coverprofile=coverage.txt -covermode=atomic ./...
	go tool cover -html=coverage.txt -o coverage.html

dev:
	docker compose -f deployments/docker-compose.yml up --build

docker-build:
	docker build -f Dockerfile.server -t kontrol/server:$(VERSION) .
	docker build -f Dockerfile.agent -t kontrol/agent:$(VERSION) .
	docker build -f Dockerfile.ui -t kontrol/ui:$(VERSION) .

migrate:
	go run ./cmd/server migrate

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/ coverage.txt coverage.html

fmt:
	gofmt -s -w .
	goimports -w .
