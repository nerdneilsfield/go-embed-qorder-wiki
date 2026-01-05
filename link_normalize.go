package repowiki

import (
	"path"
	"strings"
)

func normalizeWikiLink(href string, contentDir string) (string, bool) {
	if href == "" || strings.HasPrefix(href, "#") {
		return "", false
	}
	if strings.Contains(href, "://") || strings.HasPrefix(href, "mailto:") {
		return "", false
	}
	if strings.HasPrefix(href, "file://") {
		return "", false
	}

	pathPart := href
	fragment := ""
	if hash := strings.Index(pathPart, "#"); hash >= 0 {
		fragment = pathPart[hash:]
		pathPart = pathPart[:hash]
	}

	pathPart = strings.TrimPrefix(pathPart, "./")
	pathPart = strings.TrimPrefix(pathPart, "/")

	contentDir = strings.Trim(strings.TrimSpace(contentDir), "/")
	if contentDir == "" {
		contentDir = "."
	}

	if contentDir != "." {
		if !strings.HasPrefix(pathPart, contentDir+"/") {
			return "", false
		}
		pathPart = strings.TrimPrefix(pathPart, contentDir+"/")
	}

	pathPart = path.Clean(pathPart)
	if pathPart == "." || pathPart == "" {
		return "", false
	}
	if hasTraversal(pathPart) {
		return "", false
	}

	return "/" + pathPart + fragment, true
}

func applyLinkPrefix(path string, prefix string) string {
	trimmed := strings.TrimPrefix(path, "/")
	if prefix == "" {
		return trimmed
	}
	return prefix + trimmed
}
