package fiber

import (
	"net/http"
	"path"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

// Wrap adapts an http.Handler for mounting at a Fiber route prefix.
func Wrap(h http.Handler, mountPrefix string) fiber.Handler {
	prefix := normalizeMountPrefix(mountPrefix)
	if prefix == "/" {
		return adaptor.HTTPHandler(h)
	}

	strip := http.StripPrefix(prefix, h)
	return adaptor.HTTPHandler(strip)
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
