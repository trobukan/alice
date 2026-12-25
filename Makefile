.PHONY: dev run test vet build

dev:
	air

run:
	go run ./cmd/alice

test:
	go test ./...

vet:
	go vet ./...

build:
	go build -o bin/alice ./cmd/alice
