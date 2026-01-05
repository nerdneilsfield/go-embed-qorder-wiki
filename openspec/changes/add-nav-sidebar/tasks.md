## 1. Implementation
- [x] Add metadata parser for `meta/repowiki-metadata.json`
- [x] Define navigation tree model and lookup by current page
- [x] Render left sidebar with collapsible sections and active path highlighting
- [x] Add layout CSS for sidebar + content area
- [x] Generate stable heading IDs compatible with Qoder anchors
- [x] Normalize internal wiki links (content paths -> routed paths)
- [x] Add tests for metadata parsing and nav generation
- [x] Add integration tests for sidebar HTML and anchor IDs
- [x] Update README with navigation behavior notes

## 2. Validation
- [x] `go test ./...`
- [x] `go test -race ./...`
- [x] `go vet ./...`
