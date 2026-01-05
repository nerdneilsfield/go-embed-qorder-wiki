## 1. Implementation
- [ ] Extend Config with asset settings (Mermaid CDN / local toggle)
- [ ] Add KaTeX enable toggle with CDN/local options
- [ ] Update page rendering to include KaTeX CSS/JS and auto-render init when enabled
- [ ] Add asset path conventions for local KaTeX files
- [ ] Add unit tests covering HTML inclusion for Mermaid/KaTeX settings
- [ ] Update README to document new options and asset locations

## 2. Validation
- [ ] `go test ./...`
- [ ] `go test -race ./...`
- [ ] `go vet ./...`
