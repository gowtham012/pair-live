.PHONY: build test lint clean install run-start run-join

# Build the binary
build:
	go build -o pair-live .

# Run all tests (includes live Supabase tests, needs internet)
test:
	go test -v -timeout 60s -count=1 ./...

# Run unit tests only (no network)
test-unit:
	go test -v -run "TestSession|TestRelayProtocol|TestContext|TestFile" -count=1 ./...

# Run Supabase integration tests
test-integration:
	go test -v -run "TestSupabase|TestRelayClient" -timeout 60s -count=1 ./...

# Format code
fmt:
	gofmt -w .

# Lint (requires golangci-lint: brew install golangci-lint)
lint:
	golangci-lint run ./... 2>/dev/null || echo "Install golangci-lint: brew install golangci-lint"

# Clean build artifacts
clean:
	rm -f pair-live
	rm -rf .pair-live/

# Install to GOPATH/bin
install:
	go install .

# Cross-compile for all platforms
build-all:
	GOOS=darwin GOARCH=arm64 go build -o dist/pair-live-darwin-arm64 .
	GOOS=darwin GOARCH=amd64 go build -o dist/pair-live-darwin-amd64 .
	GOOS=linux GOARCH=amd64 go build -o dist/pair-live-linux-amd64 .
	GOOS=linux GOARCH=arm64 go build -o dist/pair-live-linux-arm64 .

# Quick start helpers
run-start:
	go run . start test-session

run-join:
	go run . join $(CODE)
