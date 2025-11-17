.PHONY: build run test clean deps

build:
	go build -o bin/qaagent ./cmd/qaagent

run:
	go run ./cmd/qaagent

test:
	go test ./...

clean:
	rm -rf bin/

deps:
	go mod download
	go mod tidy

