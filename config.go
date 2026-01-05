package repowiki

import "io/fs"

// GitSource configures how file:// links are rewritten to GitHub URLs.
type GitSource struct {
	RepoURL string // e.g. https://github.com/org/repo
	Ref     string // branch/tag/commit hash
	Subdir  string // optional repo prefix, e.g. "backend/"
}

// Config configures the RepoWiki handler.
type Config struct {
	FS         fs.FS
	Root       string
	ContentDir string
	Home       string

	Git GitSource

	EnableDirIndex bool
	EnableDirList  bool
}
