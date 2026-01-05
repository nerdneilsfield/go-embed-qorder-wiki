## ADDED Requirements

### Requirement: Core handler construction
The system SHALL provide `New(cfg Config) (http.Handler, error)` to construct a relative-root handler for embedded RepoWiki content.

#### Scenario: Config validation
- **WHEN** `cfg.FS` is nil or `cfg.Root` is empty
- **THEN** `New` returns an error

#### Scenario: Default settings
- **WHEN** `cfg.ContentDir` or `cfg.Home` are empty
- **THEN** defaults are applied (`content` and `主页.md`)

### Requirement: Routing behavior
The handler SHALL interpret request paths as relative to the mount root and serve Markdown or assets accordingly.

#### Scenario: Home page
- **WHEN** the request path is `/`
- **THEN** render `{Root}/{ContentDir}/{Home}` as HTML

#### Scenario: Markdown path
- **WHEN** the request path ends with `.md`
- **THEN** render the corresponding Markdown file as HTML

#### Scenario: No-extension path
- **WHEN** the request path has no extension
- **THEN** attempt to resolve `{path}.md`, otherwise return 404

### Requirement: Built-in assets
The handler SHALL serve embedded assets at fixed paths.

#### Scenario: CSS asset
- **WHEN** the request path is `/_assets/wiki.css`
- **THEN** return the embedded CSS asset with status 200

#### Scenario: Mermaid asset
- **WHEN** the request path is `/_assets/mermaid.min.js`
- **THEN** return the embedded Mermaid script with status 200

### Requirement: Mermaid rendering
Markdown rendering SHALL support Mermaid fenced blocks and produce HTML that Mermaid can activate on the client.

#### Scenario: Mermaid block
- **WHEN** a Markdown file contains a ` ```mermaid ` fenced block
- **THEN** the HTML contains a Mermaid-compatible element (e.g. `pre.mermaid`) and includes Mermaid initialization in the page

### Requirement: Link rewriting
The handler SHALL rewrite `file://` links to GitHub `blob` URLs using Git metadata in the config.

#### Scenario: Rewrite with fragment
- **WHEN** a Markdown link is `file://path/to/file.go#L10-L20`
- **THEN** it is rewritten to `{RepoURL}/blob/{Ref}/{Subdir}path/to/file.go#L10-L20`

#### Scenario: Unsafe paths
- **WHEN** a `file://` link includes `..` path traversal
- **THEN** it is not rewritten

### Requirement: Path traversal protection
The handler SHALL reject path traversal attempts.

#### Scenario: Traversal request
- **WHEN** the request path includes `..` or URL-encoded traversal
- **THEN** return 404

### Requirement: Adapter contracts
Gin and Fiber adapters SHALL only strip the mount prefix and delegate to the core handler.

#### Scenario: Gin strip prefix
- **WHEN** a Gin route is mounted at `/wiki/*any`
- **THEN** requests to `/wiki/a/b.md` are forwarded to the core handler as `/a/b.md`

#### Scenario: Fiber strip prefix
- **WHEN** a Fiber route is mounted at `/wiki/*`
- **THEN** requests to `/wiki/` are forwarded to the core handler as `/`
