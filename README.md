# go-embed-qorder-wiki

[![Go Reference](https://pkg.go.dev/badge/github.com/nerdneilsfield/go-embed-qorder-wiki.svg)](https://pkg.go.dev/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Report Card](https://goreportcard.com/badge/github.com/nerdneilsfield/go-embed-qorder-wiki)](https://goreportcard.com/report/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Test](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml/badge.svg)](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml)

English README. Chinese version: [README_ZH.md](README_ZH.md).

## Overview
This is a **Go library** that embeds Qoder RepoWiki content (Markdown + Mermaid + code links) into a single binary and serves it via a mountable sub-route (e.g. `/wiki`).

## Installation
```bash
go get github.com/nerdneilsfield/go-embed-qorder-wiki
```

## Quick Start (net/http)
```go
package main

import (
    "embed"
    "io/fs"
    "log"
    "net/http"

    "github.com/nerdneilsfield/go-embed-qorder-wiki"
)

//go:embed .qoder/repowiki/zh/**
var wikiFS embed.FS

func main() {
    sub, err := fs.Sub(wikiFS, ".qoder/repowiki/zh")
    if err != nil {
        log.Fatalf("failed to sub fs: %v", err)
    }

    handler, err := repowiki.New(repowiki.Config{
        FS:         sub,
        Root:       ".",
        ContentDir: "content",
        Home:       "主页.md",
        Git: repowiki.GitSource{
            RepoURL: "https://github.com/org/repo",
            Ref:     "main",
        },
    })
    if err != nil {
        log.Fatalf("failed to create handler: %v", err)
    }

    mux := http.NewServeMux()
    mux.Handle("/wiki/", http.StripPrefix("/wiki", handler))

    log.Fatal(http.ListenAndServe(":8080", mux))
}
```

## Gin / Fiber Integration
Gin:
```go
router.GET("/wiki/*any", ginadapter.Wrap(handler, "/wiki"))
```

Fiber:
```go
app.All("/wiki/*", fiberadapter.Wrap(handler, "/wiki"))
```

## Configuration Notes
- `Root` is required and should point to the RepoWiki language folder (e.g. `.qoder/repowiki/zh`).
- `ContentDir` defaults to `content`.
- `Home` defaults to `主页.md`.
- `GitSource` enables `file://` link rewrites to GitHub `blob/{ref}` URLs.

## Navigation and Anchors
- Sidebar navigation is built from `meta/repowiki-metadata.json` when present.
- Heading IDs are stable and match Qoder-style anchors (e.g. `#项目结构`).
- Links that start with `content/` are normalized to routed paths under the mount prefix.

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

## Examples
- Gin: `go run ./examples/gin`
- Fiber: `go run ./examples/fiber`

## Docs
- OpenSpec: `openspec/project.md`
- Notion: PRD / MVP / TDD pages in the project workspace
