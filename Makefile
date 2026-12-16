.PHONY: tui build vet

tui:
	go run ./cmd

build:
	go build -o bin/bucky ./cmd

vet:
	go vet ./...
