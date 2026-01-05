package repowiki

import "io/fs"

// GitSource configures how file:// links are rewritten to GitHub URLs.
type GitSource struct {
	RepoURL string // e.g. https://github.com/org/repo
	Ref     string // branch/tag/commit hash
	Subdir  string // optional repo prefix, e.g. "backend/"
}

// MermaidConfig configures Mermaid asset loading.
type MermaidConfig struct {
	UseCDN bool   // use CDN URL instead of local assets
	CDNURL string // optional; uses default CDN when empty and UseCDN is true
}

// KaTeXCDNConfig provides KaTeX CDN URLs.
type KaTeXCDNConfig struct {
	CSS          string // KaTeX CSS URL
	JS           string // KaTeX JS URL
	AutoRenderJS string // KaTeX auto-render script URL
}

// KaTeXConfig configures KaTeX rendering for math formulas.
type KaTeXConfig struct {
	Enabled bool           // enable KaTeX asset injection
	UseCDN  bool           // use CDN URLs instead of local assets
	CDN     KaTeXCDNConfig // optional; defaults applied when UseCDN is true
}

// AssetConfig configures optional assets (Mermaid and KaTeX).
type AssetConfig struct {
	Mermaid MermaidConfig
	KaTeX   KaTeXConfig
}

// Config configures the RepoWiki handler.
type Config struct {
	FS         fs.FS  // embedded or in-memory filesystem
	Root       string // path inside FS, e.g. ".qoder/repowiki/zh" or "."
	ContentDir string // default "content"
	Home       string // default "主页.md"

	Git    GitSource
	Assets AssetConfig

	EnableDirIndex bool // reserved for future directory index support
	EnableDirList  bool // reserved for directory listing (disabled by default)
}
