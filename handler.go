package repowiki

import (
	"errors"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"sync"

	"github.com/yuin/goldmark"
)

const (
	defaultContentDir = "content"
	defaultHome       = "主页.md"
)

type handler struct {
	rootFS        fs.FS
	contentDir    string
	home          string
	git           GitSource
	assets        AssetConfig
	enableDirList bool
	enableDirIdx  bool
	markdown      goldmark.Markdown
	navOnce       sync.Once
	navTree       *navTree
	navErr        error
}

// New constructs a relative-root handler for embedded RepoWiki content.
func New(cfg Config) (http.Handler, error) {
	if cfg.FS == nil {
		return nil, errors.New("fs is required")
	}
	if strings.TrimSpace(cfg.Root) == "" {
		return nil, errors.New("root is required")
	}

	contentDir := cfg.ContentDir
	if strings.TrimSpace(contentDir) == "" {
		contentDir = defaultContentDir
	}
	home := cfg.Home
	if strings.TrimSpace(home) == "" {
		home = defaultHome
	}

	root, err := normalizeConfigPath(cfg.Root)
	if err != nil {
		return nil, errors.New("invalid root path")
	}
	if root == "" && cfg.Root != "." {
		return nil, errors.New("invalid root path")
	}

	contentDir, err = normalizeConfigPath(contentDir)
	if err != nil || contentDir == "" {
		return nil, errors.New("invalid content dir")
	}

	home, err = normalizeConfigPath(home)
	if err != nil || home == "" {
		return nil, errors.New("invalid home path")
	}

	if cfg.Git.Subdir != "" {
		if _, err := normalizeConfigPath(cfg.Git.Subdir); err != nil {
			return nil, errors.New("invalid git subdir")
		}
	}

	rootFS := cfg.FS
	if root != "" {
		rootFS, err = fs.Sub(cfg.FS, root)
		if err != nil {
			return nil, err
		}
	}

	assets := normalizeAssets(cfg.Assets)

	return &handler{
		rootFS:        rootFS,
		contentDir:    contentDir,
		home:          home,
		git:           cfg.Git,
		assets:        assets,
		enableDirList: cfg.EnableDirList,
		enableDirIdx:  cfg.EnableDirIndex,
		markdown:      newMarkdownRenderer(cfg.Git, contentDir),
	}, nil
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cleanPath, trailingSlash, err := sanitizeRequestPath(r.URL.Path)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	if strings.HasPrefix(cleanPath, "/_assets/") {
		if h.serveAsset(w, cleanPath) {
			return
		}
		http.NotFound(w, r)
		return
	}

	if cleanPath == "/" {
		h.serveMarkdown(w, r, path.Join(h.contentDir, h.home), cleanPath)
		return
	}

	if trailingSlash && !h.enableDirIdx {
		http.NotFound(w, r)
		return
	}

	rel := strings.TrimPrefix(cleanPath, "/")
	if path.Ext(rel) == "" {
		rel += ".md"
	} else if path.Ext(rel) != ".md" {
		if h.enableDirList {
			http.NotFound(w, r)
			return
		}
		http.NotFound(w, r)
		return
	}

	fullPath := path.Join(h.contentDir, rel)
	h.serveMarkdown(w, r, fullPath, cleanPath)
}

func (h *handler) serveMarkdown(w http.ResponseWriter, r *http.Request, contentPath string, requestPath string) {
	payload, err := fs.ReadFile(h.rootFS, contentPath)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	linkPrefix := assetPrefixForPath(requestPath)
	body, err := renderMarkdown(h.markdown, payload, linkPrefix)
	if err != nil {
		http.Error(w, "render failed", http.StatusInternalServerError)
		return
	}

	navHTML := h.navigationHTML(requestPath, linkPrefix)
	page := renderPage(body, navHTML, linkPrefix, h.assets)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(page)
}

func (h *handler) serveAsset(w http.ResponseWriter, requestPath string) bool {
	name := strings.TrimPrefix(requestPath, "/_assets/")
	var contentType string
	switch name {
	case "wiki.css":
		contentType = "text/css; charset=utf-8"
	case "mermaid.min.js":
		contentType = "application/javascript"
	case "katex/katex.min.css":
		contentType = "text/css; charset=utf-8"
	case "katex/katex.min.js":
		contentType = "application/javascript"
	case "katex/auto-render.min.js":
		contentType = "application/javascript"
	default:
		return false
	}

	data, err := fs.ReadFile(embeddedAssets, path.Join("assets", name))
	if err != nil {
		return false
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
	return true
}

func (h *handler) navigationHTML(requestPath string, linkPrefix string) string {
	tree, err := h.navData()
	if err != nil || tree == nil || len(tree.Items) == 0 {
		return ""
	}
	currentPath := normalizeCurrentPath(requestPath, h.home)
	return renderNavigation(tree.Items, currentPath, linkPrefix)
}

func (h *handler) navData() (*navTree, error) {
	h.navOnce.Do(func() {
		h.navTree, h.navErr = loadNavTree(h.rootFS, h.contentDir)
	})
	return h.navTree, h.navErr
}
