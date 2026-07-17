# Makefile for the dsl package.
#
# TODO: wire real build/test/install targets once code lands.

.PHONY: build test install clean

build:
	go build ./cmd/dsl

test:
	go test ./...

install:
	go install ./cmd/dsl

clean:
	rm -f dsl
