APP_NAME := internetstatus

.PHONY: tidy test bench build run

tidy:
	go mod tidy

test:
	go test ./...

bench:
	go test -run '^$$' -bench . ./...

build:
	go build ./cmd/server

run:
	go run ./cmd/server
