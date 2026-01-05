# Project Context

## Purpose
This project is a **Go library** that embeds Qoder RepoWiki content (Markdown + directory structure + Mermaid + code reference links) into a single binary and serves it via an attachable sub-route (e.g. `/wiki`).

Core deliverables:
- `New(cfg Config) (http.Handler, error)` returns a relative-root handler (no mount path awareness)
- Gin/Fiber adapters mount the handler at any sub-route (StripPrefix only)

## Tech Stack
- Go: `1.23.2` (based on `go.mod` and CI)
- Web/HTTP: standard library `net/http`, `net/http/httptest`
- Filesystem: `io/fs` (host app embeds via `//go:embed` and injects `fs.FS`)
- Target adapters: Gin, Fiber (router glue only; core is `http.Handler`)
- Markdown rendering: prefer a mature renderer (e.g. `goldmark`) to cover Qoder output (including Mermaid fenced blocks)
- Repo tooling: `golangci-lint`, GitHub Actions (tag-triggered go test), `Makefile`/`justfile`

## Project Conventions

### Code Style
- Go code must pass `gofmt`; prefer `make fmt`/`just fmt` (`gofumpt` + `gci`) for consistency
- Naming: lowercase package names; exported identifiers must have GoDoc comments; avoid excessive abbreviations
- Errors: wrap with `fmt.Errorf("...: %w", err)`; never `log.Fatal`/`os.Exit` in library code
- Dependencies: prefer stdlib; third-party deps require a clear justification (size/security/maintenance)

### Architecture Patterns
- **Relative-root handler (core contract)**
  - `New(cfg)` returns a handler that only processes paths after mount prefix removal (e.g. `/`, `/a/b.md`, `/_assets/wiki.css`)
  - The mount path is controlled by the host router; `Config` must not include it
- **Adapters (router glue)**
  - Gin/Fiber `Wrap(h, mountPrefix)` only handles routing + `StripPrefix` and delegates to `h`
  - Adapters must not duplicate render/rewrite logic
- **Assets & rendering**
  - Built-in assets: `/_assets/wiki.css`, `/_assets/mermaid.min.js` (embedded by default; CDN is optional via config)
  - Markdown -> HTML must include base CSS and Mermaid init script (client-side by default)
- **Link rewriting (core value)**
  - Rewrite `file://<repoRelPath>#Lx-Ly` to GitHub links: `{RepoURL}/blob/{Ref}/{Subdir}{repoRelPath}{fragment}`
  - Degradation policy must be locked by tests (e.g. behavior when `RepoURL` is empty)
- **Security defaults (MVP musts)**
  - Reject path traversal (`..` and URL-encoded variants) with 404
  - Directory listing disabled by default; must be opt-in
  - Do not execute scripts in Markdown; raw HTML policy must be explicit (MVP recommends disabled)

### Testing Strategy
- TDD first: define behavior contracts with tests before implementing
- Layers:
  - Unit: config validation, path normalization/security, file:// rewrite
  - Integration: `httptest` against `http.Handler` for HTML/assets/404/traversal
  - Adapter: Gin/Fiber only verify routing and `StripPrefix`
- Tools: `testing`, `net/http/httptest`, `testing/fstest.MapFS`; optional golden tests for core HTML regression
- Coverage: core packages target 80%+ (behavioral coverage); CI should run `go test ./...`, `go test -race ./...`, `go vet ./...`

### Git Workflow
- Trunk-based (`main`) with PRs; each PR targets one clear MVP slice or OpenSpec change
- **Commit message rules (required, Conventional Commits)**
  - Types: `feat:` `fix:` `docs:` `test:` `refactor:` `perf:` `chore:` `ci:` `build:` `revert:`
  - Optional scope: `feat(handler): ...`, `fix(rewrite): ...`
  - Examples: `feat(handler): add file:// link rewriting`, `chore: align gofmt and lint configs`
- OpenSpec proposals required for new capabilities, breaking changes, or architecture shifts (see `openspec/AGENTS.md`)
- CI: tag pushes trigger `go test ./...` (library project, no GoReleaser)
- **Development log (required)**: record every implementation/change in Notion
  - Page: `https://www.notion.so/2df0f931dcb280309275f8a4b39dca55`
  - Format: reverse chronological order; titles use `## YYYY-MM-DD-HH:MM-summary`
  - Content: write in Chinese only; bullet points must include what/why/decisions/validation/next

## Domain Context
- Qoder generates RepoWiki content in repos: Markdown pages, directory structure, Mermaid fenced blocks (```mermaid), and code reference links (`file://...#Lx-Ly`)
- Intended usage: host app embeds the wiki via `//go:embed` and injects an `fs.FS`; the library has no external FS or network dependencies
- Key contract: the library returns a reusable relative-root `http.Handler`; mount point is defined by the host router (`/wiki`, `/docs`, etc.)
- Repository URL: `https://github.com/nerdneilsfield/go-embed-qorder-wiki`

## Important Constraints
- **Offline-first**: assets are embedded by default; CDN is optional via config
- **Mount path external**: `Config` must not include mount path; adapters/host must `StripPrefix`
- **Secure by default**: reject traversal, listing off by default, no script execution
- **Traceability**: file:// rewrites must target `{Ref}`-accurate GitHub blob URLs (branch/tag/commit)

## External Dependencies
- GitHub: only used to build links (no network calls)
- Gin/Fiber: target adapter frameworks
- Qoder: RepoWiki generator (input format and compatibility target)
