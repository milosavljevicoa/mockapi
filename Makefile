.PHONY: build run test

build:
	go build -o mockapi .

run:
	go run .

test:
	go vet ./...
	go test -race ./...
