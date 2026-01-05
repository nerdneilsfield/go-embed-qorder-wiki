package fiber

import (
	"net/http"
	"path"
	"testing"
	"testing/fstest"

	"github.com/gofiber/fiber/v2"
	repowiki "github.com/nerdneilsfield/go-embed-qorder-wiki"
)

func TestWrap(t *testing.T) {
	fsMap := fstest.MapFS{
		path.Join("repo", "content", "主页.md"): &fstest.MapFile{Data: []byte("# Home\n")},
	}
	h, err := repowiki.New(repowiki.Config{FS: fsMap, Root: "repo"})
	if err != nil {
		t.Fatalf("failed to create handler: %v", err)
	}

	app := fiber.New()
	app.All("/wiki/*", Wrap(h, "/wiki"))

	resp, err := app.Test(httptestRequest(http.MethodGet, "/wiki/"))
	if err != nil {
		t.Fatalf("fiber request failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func httptestRequest(method string, target string) *http.Request {
	req, _ := http.NewRequest(method, target, nil)
	return req
}
