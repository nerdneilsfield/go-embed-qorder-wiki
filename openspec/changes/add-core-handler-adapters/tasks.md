## 1. Implementation
- [x] Scaffold `repowiki` core package with `Config` and `New(cfg)`
- [x] Implement path normalization and traversal protection
- [x] Implement content resolution (`/`, `.md`, and no-extension -> `.md`)
- [x] Implement Markdown rendering with Mermaid block handling
- [x] Implement `file://` link rewriting using Git config
- [x] Embed and serve assets (`/_assets/wiki.css`, `/_assets/mermaid.min.js`)
- [x] Add Gin adapter (`wrap` function) with `StripPrefix`
- [x] Add Fiber adapter (`wrap` function) with `StripPrefix`
- [x] Add unit and integration tests (MapFS + httptest)
- [x] Add adapter tests for routing/strip only
- [x] Ensure README mentions adapters and usage at a high level

## 2. Validation
- [x] `go test ./...`
- [x] `go test -race ./...`
- [x] `go vet ./...`
