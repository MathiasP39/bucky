BIN := bin/bucky

.PHONY: tui build test vet clean

## tui : lance l'application sans la compiler
tui:
	go run ./cmd

## build : compile un binaire autonome dans bin/bucky
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $(BIN) ./cmd

## test : lance les tests
test:
	go test ./...

## vet : analyse statique
vet:
	go vet ./...

## clean : supprime les binaires compilés
clean:
	rm -rf bin
