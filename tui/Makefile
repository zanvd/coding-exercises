VERSION ?= dev

.PHONY: build
build:
	CGO_ENABLED=0 go build -ldflags "-X main.version=$(VERSION)" -o ../exercises .

.PHONY: test
test:
	go test -race ./...

.PHONY: fmt
fmt:
	gofmt -w .

.PHONY: lint
lint:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }
	go vet ./...
