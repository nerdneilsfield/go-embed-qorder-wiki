## 1. Implementation
- [ ] Scaffold `repowiki` core package with `Config` and `New(cfg)`
- [ ] Implement path normalization and traversal protection
- [ ] Implement content resolution (`/`, `.md`, and no-extension -> `.md`)
- [ ] Implement Markdown rendering with Mermaid block handling
- [ ] Implement `file://` link rewriting using Git config
- [ ] Embed and serve assets (`/_assets/wiki.css`, `/_assets/mermaid.min.js`)
- [ ] Add Gin adapter (`wrap` function) with `StripPrefix`
- [ ] Add Fiber adapter (`wrap` function) with `StripPrefix`
- [ ] Add unit and integration tests (MapFS + httptest)
- [ ] Add adapter tests for routing/strip only
- [ ] Ensure README mentions adapters and usage at a high level

## 2. Validation
- [ ] `go test ./...`
- [ ] `go test -race ./...`
- [ ] `go vet ./...`
