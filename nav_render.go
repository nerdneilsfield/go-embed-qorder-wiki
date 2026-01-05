package repowiki

import (
	"html"
	"path"
	"strings"
)

func renderNavigation(items []*navItem, currentPath string, linkPrefix string) string {
	if len(items) == 0 {
		return ""
	}
	currentPath = normalizeNavPath(currentPath)
	var buf strings.Builder
	buf.WriteString("<nav class=\"nav-tree\" aria-label=\"Wiki navigation\">")
	for _, item := range items {
		html, _ := renderNavItem(item, currentPath, linkPrefix, 0)
		buf.WriteString(html)
	}
	buf.WriteString("</nav>")
	return buf.String()
}

func renderNavItem(item *navItem, currentPath string, linkPrefix string, depth int) (string, bool) {
	active := item.Path != "" && normalizeNavPath(item.Path) == currentPath
	childActive := false

	var childrenHTML strings.Builder
	for _, child := range item.Children {
		childHTML, isActive := renderNavItem(child, currentPath, linkPrefix, depth+1)
		childrenHTML.WriteString(childHTML)
		if isActive {
			childActive = true
		}
	}

	hasActive := active || childActive

	var buf strings.Builder
	if len(item.Children) > 0 {
		buf.WriteString("<details class=\"nav-group\"")
		if depth == 0 || hasActive {
			buf.WriteString(" open")
		}
		buf.WriteString(">")
		buf.WriteString("<summary>")
		buf.WriteString(renderNavLabel(item, active, linkPrefix))
		buf.WriteString("</summary>")
		buf.WriteString("<div class=\"nav-children\">")
		buf.WriteString(childrenHTML.String())
		buf.WriteString("</div></details>")
		return buf.String(), hasActive
	}

	buf.WriteString("<div class=\"nav-leaf\">")
	buf.WriteString(renderNavLabel(item, active, linkPrefix))
	buf.WriteString("</div>")
	return buf.String(), hasActive
}

func renderNavLabel(item *navItem, active bool, linkPrefix string) string {
	label := html.EscapeString(item.Title)
	if item.Path == "" {
		return "<span class=\"nav-label\">" + label + "</span>"
	}

	href := linkPrefix + strings.TrimPrefix(item.Path, "/")
	var buf strings.Builder
	buf.WriteString("<a class=\"nav-link")
	if active {
		buf.WriteString(" is-active")
	}
	buf.WriteString("\" href=\"")
	buf.WriteString(html.EscapeString(href))
	buf.WriteString("\"")
	if active {
		buf.WriteString(" aria-current=\"page\"")
	}
	buf.WriteString(">")
	buf.WriteString(label)
	buf.WriteString("</a>")
	return buf.String()
}

func normalizeNavPath(p string) string {
	if p == "" {
		return ""
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return path.Clean(p)
}

func normalizeCurrentPath(requestPath string, home string) string {
	clean := path.Clean(requestPath)
	if clean == "." || clean == "" {
		clean = "/"
	}
	if clean == "/" {
		home = strings.TrimPrefix(home, "/")
		if home == "" {
			return "/"
		}
		clean = "/" + home
	}
	if path.Ext(clean) == "" {
		clean += ".md"
	}
	return clean
}
