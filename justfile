# list all available commands
default:
    @just --list

# run tests
test:
    go test ./...

# run tests with race detector
test-race:
    go test -race ./...

# run go vet
vet:
    go vet ./...

# run go mod tidy
tidy:
    go mod tidy

# format go files
fmt:
    gofumpt -w .
    gci write .

# run linter
lint:
    mkdir -p .cache/go-build .cache/golangci-lint
    GOCACHE="$(pwd)/.cache/go-build" GOLANGCI_LINT_CACHE="$(pwd)/.cache/golangci-lint" golangci-lint run -c .golangci.yml
