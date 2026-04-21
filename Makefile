.PHONY: all build test fmt vet tidy coverage clean

all: fmt vet test

build:
	go build ./...

test:
	go test ./... -race -count=1 -timeout 60s

test/verbose:
	go test ./... -race -count=1 -v -timeout 60s

coverage:
	go test ./... -race -count=1 -coverprofile=coverage.out -timeout 60s
	go tool cover -func=coverage.out
	go tool cover -html=coverage.out -o coverage.html

fmt:
	gofmt -w .

vet:
	go vet ./...

tidy:
	go mod tidy

clean:
	rm -f coverage.out coverage.html
