# go-embed-qorder-wiki

[![Go Reference](https://pkg.go.dev/badge/github.com/nerdneilsfield/go-embed-qorder-wiki.svg)](https://pkg.go.dev/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Report Card](https://goreportcard.com/badge/github.com/nerdneilsfield/go-embed-qorder-wiki)](https://goreportcard.com/report/github.com/nerdneilsfield/go-embed-qorder-wiki)
[![Go Test](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml/badge.svg)](https://github.com/nerdneilsfield/go-embed-qorder-wiki/actions/workflows/go-test.yml)

## 概述
这是一个 **Go 库**，用于将 Qoder 生成的 RepoWiki 以 embed 方式打包进二进制，并在运行时通过可挂载的子路由（如 `/wiki`）对外提供浏览。

## MVP 目标
- `New(cfg Config) (http.Handler, error)`：返回相对根 Handler（不感知 mount path）
- 支持 Markdown 渲染与 Mermaid（client-side）
- 将 `file://...#Lx-Ly` 改写为 GitHub `blob/{ref}` 链接
- 内置静态资源（`/_assets/wiki.css`、`/_assets/mermaid.min.js`）
- Gin/Fiber 轻薄适配层（仅做 `StripPrefix`）

## 关键约定
- 挂载路径由业务路由决定，`Config` 中不包含 mount path
- 默认拒绝 path traversal（含编码变体）
- 默认不提供目录 listing
- 资源不依赖外网 CDN

## 项目状态
WIP，规范以 Notion 中 PRD/MVP/TDD 为准。

## 资料
- OpenSpec：`openspec/project.md`
- Notion：项目中的 PRD/MVP/TDD 页面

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
