package repowiki

import (
	"errors"
	"net/url"
	"path"
	"strings"
)

var errInvalidPath = errors.New("invalid path")

func hasTraversal(p string) bool {
	if strings.Contains(p, "\\") {
		return true
	}
	for _, segment := range strings.Split(p, "/") {
		if segment == ".." {
			return true
		}
	}
	return false
}

func sanitizeRequestPath(raw string) (string, bool, error) {
	if raw == "" {
		raw = "/"
	}
	unescaped, err := url.PathUnescape(raw)
	if err != nil {
		return "", false, errInvalidPath
	}
	if !strings.HasPrefix(unescaped, "/") {
		unescaped = "/" + unescaped
	}
	trailingSlash := strings.HasSuffix(unescaped, "/") && unescaped != "/"
	if hasTraversal(unescaped) {
		return "", false, errInvalidPath
	}
	clean := path.Clean(unescaped)
	if clean == "." {
		clean = "/"
	}
	return clean, trailingSlash, nil
}

func normalizeConfigPath(input string) (string, error) {
	value := strings.TrimSpace(input)
	if value == "" {
		return "", nil
	}
	value = strings.TrimPrefix(value, "/")
	if hasTraversal(value) {
		return "", errInvalidPath
	}
	clean := path.Clean(value)
	if clean == "." {
		return "", nil
	}
	return clean, nil
}

func assetPrefixForPath(cleanPath string) string {
	if cleanPath == "/" {
		return ""
	}
	dir := path.Dir(cleanPath)
	if dir == "/" {
		return ""
	}
	dir = strings.Trim(dir, "/")
	if dir == "" {
		return ""
	}
	depth := strings.Count(dir, "/") + 1
	return strings.Repeat("../", depth)
}
