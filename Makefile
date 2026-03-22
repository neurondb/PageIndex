.PHONY: build test clean install fmt vet lint install-git-hooks

# Build the CLI binary
build:
	go build -o bin/pageindex ./cmd/pageindex

# Run tests
test:
	go test ./... -v

# Run tests with coverage
test-coverage:
	go test ./... -cover -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html

# Format code
fmt:
	go fmt ./...
	gofmt -s -w .

# Run go vet
vet:
	go vet ./...

# Install dependencies
deps:
	go mod download
	go mod tidy

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Install the binary
install: build
	cp bin/pageindex /usr/local/bin/pageindex

# Run all checks
check: fmt vet test

# Use repo-managed git hooks (strips Made-with: lines from commit messages)
install-git-hooks:
	chmod +x scripts/git-hooks/commit-msg
	git config core.hooksPath scripts/git-hooks
	@echo "core.hooksPath=scripts/git-hooks (commit-msg strips Made-with:*)"

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 go build -o bin/pageindex-linux-amd64 ./cmd/pageindex
	GOOS=darwin GOARCH=amd64 go build -o bin/pageindex-darwin-amd64 ./cmd/pageindex
	GOOS=darwin GOARCH=arm64 go build -o bin/pageindex-darwin-arm64 ./cmd/pageindex
	GOOS=windows GOARCH=amd64 go build -o bin/pageindex-windows-amd64.exe ./cmd/pageindex
