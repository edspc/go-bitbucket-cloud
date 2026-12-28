.PHONY: build lint test snyk osv release-snapshot

build:
	go build ./...

lint:
	golangci-lint run ./...

test:
	go test -race ./...

snyk:
	snyk test
	snyk code test

osv:
	osv-scanner scan source --recursive --no-call-analysis=go .

release-snapshot: build
	goreleaser release --snapshot --clean
