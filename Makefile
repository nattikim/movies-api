.PHONY: run test vet fmt check-format build check

run:
	go run ./cmd/movies-api

test:
	go test ./...

vet:
	go vet ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

check-format:
	test -z "$$(gofmt -l .)"

build:
	mkdir -p bin
	go build -o bin/movies-api ./cmd/movies-api

check: check-format vet test build
