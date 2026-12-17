# Go não lê o .env sozinho: os alvos abaixo exportam as variáveis antes de rodar.
.PHONY: run test lint cover build docker

run:
	set -a && . ./.env && set +a && go run .

test:
	go test -race ./...

lint:
	gofmt -l . && go vet ./...

cover:
	go test -coverprofile=coverage.out ./... && go tool cover -func=coverage.out | tail -1

build:
	CGO_ENABLED=0 go build -o bin/api .

docker:
	docker build -t financeiro-api .
