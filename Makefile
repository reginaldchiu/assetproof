.PHONY: buld test test-race run fmt vet clean

build:
	go build -o bin/assetproof-api ./cmd/api

run:
	go run ./cmd/api

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

clean:
	rm -rf bin dist
