SHELL   := /bin/bash -euo pipefail
TIMEOUT := 2s
GOFLAGS := -mod=vendor

# run diff lint
.PHONY: lint
lint:
	$(info #Running lint from master...)
	golangci-lint run --new-from-rev=origin/master --config=.golangci.yml ./...

# run full lint
.PHONY: lint-full
lint-full:
	$(info #Running lint...)
	golangci-lint run --config=.golangci.yml ./...

.DEFAULT_GOAL = test

export PATH := $(PWD)/bin:$(PATH)

.PHONY: vendor
vendor:
	go mod tidy && go mod download && go mod vendor && go mod verify

.PHONY: test
test:
	go test -cover -race -count 1 -timeout $(TIMEOUT) ./...
