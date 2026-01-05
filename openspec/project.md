# Project Context

## Purpose
本项目是一个 **Go Library**：将 Qoder 生成的 RepoWiki（Markdown + 目录结构 + Mermaid + 代码引用链接）在 **生产环境以 embed 方式随二进制发布**，并在服务运行时通过一个可挂载的子路由（如 `/wiki`）访问。

核心交付物：
- `New(cfg Config) (http.Handler, error)`：返回一个“相对根 Handler”（不持有 mount path 概念）
- Gin/Fiber 适配层：把该 Handler 轻薄地挂到任意子路由上（负责 `StripPrefix`）

## Tech Stack
- Go：`1.23.2`（以 `go.mod` 与 CI 为准）
- Web/HTTP：标准库 `net/http`、`net/http/httptest`
- 文件系统：`io/fs`（由业务方 `//go:embed`，把 `fs.FS` 注入本库）
- 计划适配：Gin、Fiber（作为 Router glue；核心仍为 `http.Handler`）
- 计划 Markdown 渲染：优先选择成熟渲染器（例如 `goldmark`），以满足 Qoder 输出的常见语法（含 Mermaid fenced code）
- 现有仓库工具链：`golangci-lint`、GitHub Actions（tag 触发 go test）、`Makefile`/`justfile`

## Project Conventions

### Code Style
- Go 代码必须 `gofmt` 通过；优先用 `make fmt`/`just fmt`（`gofumpt` + `gci`）保持一致风格
- 命名：包名全小写且简短；导出符号必须有 GoDoc 注释；避免缩写滥用
- 错误处理：使用 `fmt.Errorf("...: %w", err)` 包装；不要在库层 `log.Fatal`/`os.Exit`
- 依赖：优先标准库；引入第三方需给出明确理由（体积/安全/维护成本）

### Architecture Patterns
- **相对根 Handler（核心契约）**
  - `New(cfg)` 返回的 Handler 只处理 **去掉 mount prefix 后** 的相对路径（例如 `/`、`/a/b.md`、`/_assets/wiki.css`）
  - mount path 由业务应用路由决定，`Config` 中 **禁止出现 mountPath**
- **适配层（路由胶水）**
  - Gin/Fiber 的 `Wrap(h, mountPrefix)` 只负责：路由匹配 + `StripPrefix` + 交给 `h`
  - 适配层不重复实现渲染/改写逻辑（避免双份行为）
- **资源与渲染**
  - 内置静态资源：`/_assets/wiki.css`、`/_assets/mermaid.min.js`（库内 embed，避免外网依赖）
  - Markdown → HTML：输出页面包含基础 CSS 引用与 Mermaid 初始化脚本（默认 client-side）
- **链接改写（核心价值）**
  - 将 Qoder 生成的 `file://<repoRelPath>#Lx-Ly` 改写为 GitHub 可访问链接：`{RepoURL}/blob/{Ref}/{Subdir}{repoRelPath}{fragment}`
  - 容错/降级策略必须由测试固化（例如 `RepoURL` 为空时是否不改写）
- **安全默认值（MVP 必须）**
  - 严格拒绝 path traversal：`..` 及 URL 编码变体统一 404
  - 默认不提供目录 listing；若要开启必须显式开关
  - 默认不执行 Markdown 内脚本；原始 HTML 的支持策略需要明确（MVP 推荐默认禁用）

### Testing Strategy
- TDD：先用测试定义“行为契约”，再实现功能，减少路径/改写规则返工
- 分层：
  - Unit：配置校验、路径规范化/安全、file:// 链接改写
  - Integration：`httptest` 对 `http.Handler` 发请求断言 HTML/资源/404/traversal
  - Adapter：Gin/Fiber 只测 `StripPrefix` 与路由匹配，不重复测渲染细节
- 工具：`testing`、`net/http/httptest`、`testing/fstest.MapFS`；可选 golden tests（核心页面 HTML 结构回归）
- 建议门槛：核心包覆盖率目标 80%+（以行为覆盖为主）；CI 建议包含 `go test ./...`、`go test -race ./...`、`go vet ./...`

### Git Workflow
- 主干开发（`main`）+ PR，小步提交；每个 PR 对齐一个明确目标（MVP 的一个切片/一个 openspec change）
- **Commit message 规范（必须，Conventional Commits 风格）**
  - 类型前缀（必选）：`feat:` `fix:` `docs:` `test:` `refactor:` `perf:` `chore:` `ci:` `build:` `revert:`
  - 可选 scope：`feat(handler): ...`、`fix(rewrite): ...`
  - 示例：`feat(handler): 支持 file:// 链接改写`、`chore: 统一 gofmt 与 lint 配置`
- 变更提案：新增能力/破坏性变更/架构调整等，先走 OpenSpec proposal（见 `openspec/AGENTS.md`）
- CI：每次 tag 提交触发 `go test ./...`（库项目不需要 GoReleaser）
- **开发日志（强制）**：每次实现/调整都要记录到 Notion「codex 开发日志」
  - 页面：`https://www.notion.so/2df0f931dcb280309275f8a4b39dca55`
  - 格式：倒序（最新在最上），标题使用 `## YYYY-MM-DD-HH:MM-摘要`
  - 内容：中文、要点式，至少包含“做了什么/为什么/关键决策/验证方式/下一步”

## Domain Context
- Qoder 在仓库内生成 RepoWiki：Markdown 页面、目录结构、Mermaid fenced code（```mermaid）、以及代码引用链接（`file://...#Lx-Ly`）
- 目标使用方式：业务方在主程序中 `//go:embed` wiki 目录，然后将 `fs.FS` 注入本库；本库不依赖外部文件系统与网络环境
- 关键契约：库返回可复用的相对根 `http.Handler`，由业务路由决定挂载点（`/wiki`、`/docs` 等）
- 仓库地址：`https://github.com/nerdneilsfield/go-embed-qorder-wiki`

## Important Constraints
- **离线/无外网依赖**：CSS/Mermaid 等资源由库内置，禁止依赖 CDN
- **挂载路径外置**：`Config` 不包含 mount path；必须由适配层/业务路由 `StripPrefix`
- **安全默认值**：拒绝 path traversal；默认关闭目录 listing；Markdown 渲染避免脚本执行
- **可追溯性**：file:// 改写必须指向 `{Ref}` 对应的 GitHub blob（支持 branch/tag/commit hash）

## External Dependencies
- GitHub：仅用于生成跳转链接（不做任何网络请求）
- Gin/Fiber：作为适配层目标框架
- Qoder：RepoWiki 生成器（作为输入约束与兼容目标）
