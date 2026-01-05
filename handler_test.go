package repowiki

import (
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"testing"
	"testing/fstest"
)

func TestNewValidation(t *testing.T) {
	_, err := New(Config{})
	if err == nil {
		t.Fatalf("expected error for missing fs and root")
	}

	_, err = New(Config{FS: fstest.MapFS{}, Root: ""})
	if err == nil {
		t.Fatalf("expected error for empty root")
	}

	_, err = New(Config{FS: fstest.MapFS{}, Root: "repo", ContentDir: "../bad"})
	if err == nil {
		t.Fatalf("expected error for invalid content dir")
	}
}

func TestServeHomeDefault(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "# Home\n",
	}, Config{Root: "repo"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "<h1 id=\"Home\">Home</h1>") {
		t.Fatalf("expected rendered home content")
	}
}

func TestServeMarkdownAndNoExtension(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/a/b.md": "# Doc\n",
	}, Config{Root: "repo"})

	req := httptest.NewRequest(http.MethodGet, "/a/b.md", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/a/b", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for no-extension path, got %d", rec.Code)
	}
}

func TestTraversalRejected(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "# Home\n",
	}, Config{Root: "repo"})

	cases := []string{"/../x.md", "/%2e%2e/x.md"}
	for _, p := range cases {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for %s, got %d", p, rec.Code)
		}
	}
}

func TestAssets(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "# Home\n",
	}, Config{Root: "repo"})

	cases := []string{"/_assets/wiki.css", "/_assets/mermaid.min.js"}
	for _, p := range cases {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", p, rec.Code)
		}
	}
}

func TestMermaidRendering(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "```mermaid\ngraph TD\nA-->B\n```\n",
	}, Config{Root: "repo"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "<pre class=\"mermaid\">") {
		t.Fatalf("expected mermaid block")
	}
	if !strings.Contains(body, "mermaid.min.js") {
		t.Fatalf("expected mermaid script include")
	}
}

func TestMermaidCDN(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "# Home\n",
	}, Config{
		Root: "repo",
		Assets: AssetConfig{
			Mermaid: MermaidConfig{
				UseCDN: true,
				CDNURL: "https://cdn.example/mermaid.min.js",
			},
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if !strings.Contains(rec.Body.String(), "https://cdn.example/mermaid.min.js") {
		t.Fatalf("expected mermaid CDN script include")
	}
}

func TestKaTeXLocalAssets(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "# Math\n",
	}, Config{
		Root: "repo",
		Assets: AssetConfig{
			KaTeX: KaTeXConfig{
				Enabled: true,
			},
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "_assets/katex/katex.min.css") {
		t.Fatalf("expected KaTeX CSS include")
	}
	if !strings.Contains(body, "_assets/katex/katex.min.js") {
		t.Fatalf("expected KaTeX JS include")
	}
	if !strings.Contains(body, "_assets/katex/auto-render.min.js") {
		t.Fatalf("expected KaTeX auto-render include")
	}
}

func TestKaTeXCDNAssets(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "# Math\n",
	}, Config{
		Root: "repo",
		Assets: AssetConfig{
			KaTeX: KaTeXConfig{
				Enabled: true,
				UseCDN:  true,
				CDN: KaTeXCDNConfig{
					CSS:          "https://cdn.example/katex.min.css",
					JS:           "https://cdn.example/katex.min.js",
					AutoRenderJS: "https://cdn.example/auto-render.min.js",
				},
			},
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "https://cdn.example/katex.min.css") {
		t.Fatalf("expected KaTeX CDN CSS include")
	}
	if !strings.Contains(body, "https://cdn.example/katex.min.js") {
		t.Fatalf("expected KaTeX CDN JS include")
	}
	if !strings.Contains(body, "https://cdn.example/auto-render.min.js") {
		t.Fatalf("expected KaTeX CDN auto-render include")
	}
}

func TestFileLinkRewrite(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "[ref](file://internal/a.go#L1-L2)",
	}, Config{
		Root: "repo",
		Git: GitSource{
			RepoURL: "https://github.com/org/repo",
			Ref:     "main",
			Subdir:  "backend",
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	expected := "https://github.com/org/repo/blob/main/backend/internal/a.go#L1-L2"
	if !strings.Contains(rec.Body.String(), expected) {
		t.Fatalf("expected rewritten link")
	}
}

func newTestHandler(t *testing.T, files map[string]string, cfg Config) http.Handler {
	t.Helper()
	root := cfg.Root
	if root == "" {
		root = "repo"
	}

	fsMap := fstest.MapFS{}
	for relPath, content := range files {
		fullPath := relPath
		if root != "." {
			fullPath = path.Join(root, relPath)
		}
		fsMap[fullPath] = &fstest.MapFile{Data: []byte(content)}
	}

	cfg.FS = fsMap
	if cfg.Root == "" {
		cfg.Root = root
	}

	h, err := New(cfg)
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}
	return h
}
