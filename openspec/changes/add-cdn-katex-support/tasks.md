## 1. Implementation
- [x] Extend Config with asset settings (Mermaid CDN / local toggle)
- [x] Add KaTeX enable toggle with CDN/local options
- [x] Update page rendering to include KaTeX CSS/JS and auto-render init when enabled
- [x] Add asset path conventions for local KaTeX files
- [x] Add unit tests covering HTML inclusion for Mermaid/KaTeX settings
- [x] Update README to document new options and asset locations

## 2. Validation
- [x] `go test ./...`
- [x] `go test -race ./...`
- [x] `go vet ./...`
