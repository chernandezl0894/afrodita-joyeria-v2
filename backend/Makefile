.PHONY: fmt lint test build lambda run

fmt:
	gofmt -w .

lint:
	golangci-lint run

test:
	go test ./... -race -cover

build:
	go build ./...

lambda:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bootstrap ./cmd/api

run:
	go run ./cmd/api
