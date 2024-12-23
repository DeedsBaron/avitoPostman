all: test

.PHONY: all vendor test check fmt imports vet

vendor:
	dep ensure

test: check
	go test -v ./...

check: fmt vet

fmt:
	go fmt ./...

vet:
	go vet ./...
