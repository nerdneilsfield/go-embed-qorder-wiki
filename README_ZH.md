# go-embed-qorder-wiki

[![Go Reference](https://pkg.go.dev/badge/github.com/nerdneilsfield/go-embed-qorder-wiki.svg)](https://pkg.go.dev/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Report Card](https://goreportcard.com/badge/github.com/nerdneilsfield/go-embed-qorder-wiki)](https://goreportcard.com/report/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Test](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml/badge.svg)](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml)

## 概述
这是一个 **Go 库**，用于将 Qoder RepoWiki（Markdown + Mermaid + 代码引用）以 embed 方式打包进二进制，并通过子路由（如 `/wiki`）对外提供浏览。

## 安装
```bash
go get github.com/nerdneilsfield/go-embed-qorder-wiki
```

## 快速开始（net/http）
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

## Gin / Fiber 集成
Gin：
```go
router.GET("/wiki/*any", ginadapter.Wrap(handler, "/wiki"))
```

Fiber：
```go
app.All("/wiki/*", fiberadapter.Wrap(handler, "/wiki"))
```

## 配置说明
- `Root` 必填，指向 RepoWiki 的语言目录（如 `.qoder/repowiki/zh`）。
- `ContentDir` 默认 `content`。
- `Home` 默认 `主页.md`。
- 设置 `GitSource` 可将 `file://` 链接改写为 GitHub `blob/{ref}`。

## 导航与锚点
- 侧边栏导航会在存在 `meta/repowiki-metadata.json` 时自动生成。
- 标题 ID 稳定，兼容 Qoder 的锚点（例如 `#项目结构`）。
- 以 `content/` 开头的链接会被规范化为挂载路径下的路由链接。

## 资源配置（CDN + KaTeX）
Mermaid 和 KaTeX 可选择本地资源或 CDN。启用 CDN 后如未提供 URL，会使用默认值。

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

本地 KaTeX 资源路径：
- `assets/katex/katex.min.css`
- `assets/katex/katex.min.js`
- `assets/katex/auto-render.min.js`

## 示例
- Gin: `go run ./examples/gin`
- Fiber: `go run ./examples/fiber`

## 资料
- OpenSpec：`openspec/project.md`
- Notion：项目中的 PRD/MVP/TDD 页面
