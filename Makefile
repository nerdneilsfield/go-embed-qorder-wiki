.DEFAULT_GOAL := help

.PHONY: help
help: ## list makefile targets
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'

.PHONY: test
test: ## run tests
	go test ./...

.PHONY: test-race
test-race: ## run tests with race detector
	go test -race ./...

.PHONY: vet
vet: ## run go vet
	go vet ./...

.PHONY: tidy
tidy: ## run go mod tidy
	go mod tidy

.PHONY: fmt
fmt: ## format go files
	gofumpt -w .
	gci write .

.PHONY: lint
lint: ## lint go files
	@mkdir -p .cache/go-build .cache/golangci-lint
	GOCACHE="$(CURDIR)/.cache/go-build" GOLANGCI_LINT_CACHE="$(CURDIR)/.cache/golangci-lint" golangci-lint run -c .golangci.yml
