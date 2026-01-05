package gin

import (
	"net/http"
	"path"
	"strings"

	gingonic "github.com/gin-gonic/gin"
)

// Wrap adapts an http.Handler for mounting at a Gin route prefix.
func Wrap(h http.Handler, mountPrefix string) gingonic.HandlerFunc {
	prefix := normalizeMountPrefix(mountPrefix)
	if prefix == "/" {
		return func(c *gingonic.Context) {
			h.ServeHTTP(c.Writer, c.Request)
		}
	}

	strip := http.StripPrefix(prefix, h)
	return func(c *gingonic.Context) {
		strip.ServeHTTP(c.Writer, c.Request)
	}
}

func normalizeMountPrefix(prefix string) string {
	value := strings.TrimSpace(prefix)
	if value == "" {
		return "/"
	}
	if !strings.HasPrefix(value, "/") {
		value = "/" + value
	}
	value = path.Clean(value)
	if value == "." {
		return "/"
	}
	return value
}
