.PHONY: run test vet fmt check-format build check

run:
	go run ./cmd/movies-api

test:
	go test ./internal/handler

vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go')

check-format:
	test -z "$$(gofmt -l .)"

build:
	mkdir -p bin
	go build -o bin/movies-api ./cmd/movies-api

swagger:
	swag init -g cmd/movies-api/main.go

check: check-format vet test build
