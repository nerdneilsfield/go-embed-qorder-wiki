## 1. Implementation
- [ ] Add metadata parser for `meta/repowiki-metadata.json`
- [ ] Define navigation tree model and lookup by current page
- [ ] Render left sidebar with collapsible sections and active path highlighting
- [ ] Add layout CSS for sidebar + content area
- [ ] Generate stable heading IDs compatible with Qoder anchors
- [ ] Normalize internal wiki links (content paths -> routed paths)
- [ ] Add tests for metadata parsing and nav generation
- [ ] Add integration tests for sidebar HTML and anchor IDs
- [ ] Update README with navigation behavior notes

## 2. Validation
- [ ] `go test ./...`
- [ ] `go test -race ./...`
- [ ] `go vet ./...`
