.PHONY: test bdd build run run-follow

BINARY := webstatus
RUN_ARGS ?= --verbose https://example.com
RUN_FOLLOW_ARGS ?= --follow-redirects --verbose https://google.com

test:
	go test ./...

bdd:
	go test ./test/bdd/... -v

build:
	go build -o $(BINARY) ./cmd/webstatus

run:
	go run ./cmd/webstatus $(RUN_ARGS)

run-follow:
	go run ./cmd/webstatus $(RUN_FOLLOW_ARGS)
