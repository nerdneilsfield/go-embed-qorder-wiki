package repowiki

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNavigationSidebarRendered(t *testing.T) {
	metadata := `{"wiki_items":[{"id":"root","title":"Home"},{"id":"child","title":"Child"}],"knowledge_relations":[{"source_id":"root","target_id":"child","relationship_type":"PARENT_CHILD"}]}`
	h := newTestHandler(t, map[string]string{
		"content/Home.md":             "# Home\n",
		"content/Child.md":            "# Child\n",
		"meta/repowiki-metadata.json": metadata,
		"content/主页.md":               "# Home\n",
	}, Config{Root: "repo"})

	req := httptest.NewRequest(http.MethodGet, "/Home.md", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "class=\"sidebar\"") {
		t.Fatalf("expected sidebar layout")
	}
	if !strings.Contains(body, "href=\"Home.md\"") {
		t.Fatalf("expected home link")
	}
	if !strings.Contains(body, "href=\"Child.md\"") {
		t.Fatalf("expected child link")
	}
	if !strings.Contains(body, "aria-current=\"page\"") {
		t.Fatalf("expected active nav item")
	}
}

func TestHeadingAnchorIDs(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/主页.md": "## 项目结构\n",
	}, Config{Root: "repo"})

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "<h2 id=\"项目结构\">项目结构</h2>") {
		t.Fatalf("expected stable heading id")
	}
}

func TestContentLinkNormalization(t *testing.T) {
	h := newTestHandler(t, map[string]string{
		"content/dir/page.md": "[Child](content/Child.md)",
		"content/Child.md":    "# Child\n",
		"content/主页.md":       "# Home\n",
	}, Config{Root: "repo"})

	req := httptest.NewRequest(http.MethodGet, "/dir/page.md", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	body := rec.Body.String()
	if !strings.Contains(body, "href=\"../Child.md\"") {
		t.Fatalf("expected normalized content link")
	}
}
