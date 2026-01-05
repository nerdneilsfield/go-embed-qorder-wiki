package repowiki

import "strings"

func rewriteFileLink(href string, git GitSource) (string, bool) {
	if !strings.HasPrefix(href, "file://") {
		return "", false
	}

	pathPart := strings.TrimPrefix(href, "file://")
	fragment := ""
	if hash := strings.Index(pathPart, "#"); hash >= 0 {
		fragment = pathPart[hash+1:]
		pathPart = pathPart[:hash]
	}
	pathPart = strings.TrimPrefix(pathPart, "/")
	if pathPart == "" {
		return "", false
	}
	if hasTraversal(pathPart) {
		return "", false
	}

	repoURL := strings.TrimSuffix(strings.TrimSpace(git.RepoURL), "/")
	ref := strings.TrimSpace(git.Ref)
	if repoURL == "" || ref == "" {
		return "", false
	}

	subdir := strings.Trim(git.Subdir, "/")
	if subdir != "" {
		pathPart = subdir + "/" + pathPart
	}

	link := repoURL + "/blob/" + ref + "/" + pathPart
	if fragment != "" {
		link += "#" + fragment
	}
	return link, true
}
