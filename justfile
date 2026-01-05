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
    golangci-lint run -c .golangci.yml
