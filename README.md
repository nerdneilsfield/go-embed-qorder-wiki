# go-embed-qorder-wiki

[![Go Reference](https://pkg.go.dev/badge/github.com/nerdneilsfield/go-embed-qorder-wiki.svg)](https://pkg.go.dev/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Report Card](https://goreportcard.com/badge/github.com/nerdneilsfield/go-embed-qorder-wiki)](https://goreportcard.com/report/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Test](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml/badge.svg)](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml)

English README. Chinese version: [README_ZH.md](README_ZH.md).

## Overview
This is a **Go library** that embeds Qoder RepoWiki content into a single binary and serves it via an attachable sub-router (e.g. `/wiki`).

## MVP Goals
- `New(cfg Config) (http.Handler, error)` returns a relative-root handler (no mount path awareness)
- Markdown rendering with Mermaid (client-side)
- Rewrite `file://...#Lx-Ly` to GitHub `blob/{ref}` links
- Built-in assets (`/_assets/wiki.css`, `/_assets/mermaid.min.js`)
- Thin Gin/Fiber adapters (StripPrefix only)

## Conventions
- Mount path is controlled by the host router; `Config` must not include it
- Path traversal is rejected (including encoded variants)
- Directory listing is disabled by default
- No CDN dependency for assets

## Status
WIP. Specs are driven by the PRD/MVP/TDD documents in the Notion project.

## Docs
- OpenSpec: `openspec/project.md`
- Notion: PRD / MVP / TDD pages in the project workspace

## Examples
- Gin: `go run ./examples/gin`
- Fiber: `go run ./examples/fiber`

## Asset Options (CDN + KaTeX)
Mermaid and KaTeX can be served from local assets or CDN. CDN URLs are optional; defaults are used when omitted.

```go
cfg := repowiki.Config{
    Assets: repowiki.AssetConfig{
        Mermaid: repowiki.MermaidConfig{
            UseCDN: true,
            CDNURL: "https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.min.js",
        },
        KaTeX: repowiki.KaTeXConfig{
            Enabled: true,
            UseCDN:  true,
            CDN: repowiki.KaTeXCDNConfig{
                CSS:          "https://cdn.jsdelivr.net/npm/katex@0.16.9/dist/katex.min.css",
                JS:           "https://cdn.jsdelivr.net/npm/katex@0.16.9/dist/katex.min.js",
                AutoRenderJS: "https://cdn.jsdelivr.net/npm/katex@0.16.9/dist/contrib/auto-render.min.js",
            },
        },
    },
}
```

Local KaTeX assets are expected at:
- `assets/katex/katex.min.css`
- `assets/katex/katex.min.js`
- `assets/katex/auto-render.min.js`
