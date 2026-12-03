.PHONY: build test test-race run fmt vet clean

build:
	mkdir -p bin
	go build -o bin/assetproof-api ./cmd/api

run:
	go run ./cmd/api

test:
	go test -count=1 ./...

test-race:
	go test -race -count=1 ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

clean:
	rm -rf bin dist
