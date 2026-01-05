package gin

import (
	"net/http"
	"net/http/httptest"
	"path"
	"testing"
	"testing/fstest"

	gingonic "github.com/gin-gonic/gin"
	repowiki "github.com/nerdneilsfield/go-embed-qorder-wiki"
)

func TestWrap(t *testing.T) {
	gingonic.SetMode(gingonic.ReleaseMode)

	fsMap := fstest.MapFS{
		path.Join("repo", "content", "主页.md"): &fstest.MapFile{Data: []byte("# Home\n")},
	}
	h, err := repowiki.New(repowiki.Config{FS: fsMap, Root: "repo"})
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	router := gingonic.New()
	router.GET("/wiki/*any", Wrap(h, "/wiki"))

	req := httptest.NewRequest(http.MethodGet, "/wiki/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
}
