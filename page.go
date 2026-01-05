package repowiki

import "bytes"

func renderPage(body []byte, navHTML string, assetPrefix string, assets AssetConfig) []byte {
	cssPath := assetPrefix + "_assets/wiki.css"
	mermaidPath := assetPrefix + "_assets/mermaid.min.js"
	if assets.Mermaid.UseCDN && assets.Mermaid.CDNURL != "" {
		mermaidPath = assets.Mermaid.CDNURL
	}

	katexEnabled := assets.KaTeX.Enabled
	katexCSS := assetPrefix + "_assets/katex/katex.min.css"
	katexJS := assetPrefix + "_assets/katex/katex.min.js"
	katexAutoRenderJS := assetPrefix + "_assets/katex/auto-render.min.js"
	if assets.KaTeX.UseCDN && assets.KaTeX.CDN.CSS != "" {
		katexCSS = assets.KaTeX.CDN.CSS
	}
	if assets.KaTeX.UseCDN && assets.KaTeX.CDN.JS != "" {
		katexJS = assets.KaTeX.CDN.JS
	}
	if assets.KaTeX.UseCDN && assets.KaTeX.CDN.AutoRenderJS != "" {
		katexAutoRenderJS = assets.KaTeX.CDN.AutoRenderJS
	}

	var buf bytes.Buffer
	buf.WriteString("<!doctype html>")
	buf.WriteString("<html lang=\"en\">")
	buf.WriteString("<head>")
	buf.WriteString("<meta charset=\"utf-8\" />")
	buf.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" />")
	buf.WriteString("<link rel=\"stylesheet\" href=\"")
	buf.WriteString(cssPath)
	buf.WriteString("\" />")
	if katexEnabled {
		buf.WriteString("<link rel=\"stylesheet\" href=\"")
		buf.WriteString(katexCSS)
		buf.WriteString("\" />")
	}
	buf.WriteString("</head>")
	buf.WriteString("<body>")
	if navHTML != "" {
		buf.WriteString("<div class=\"layout\">")
		buf.WriteString("<aside class=\"sidebar\">")
		buf.WriteString("<div class=\"sidebar-title\">RepoWiki</div>")
		buf.WriteString(navHTML)
		buf.WriteString("</aside>")
		buf.WriteString("<main class=\"content\">")
		buf.WriteString("<div class=\"page\">")
		buf.Write(body)
		buf.WriteString("</div>")
		buf.WriteString("</main>")
		buf.WriteString("</div>")
	} else {
		buf.WriteString("<main class=\"content content--solo\">")
		buf.WriteString("<div class=\"page\">")
		buf.Write(body)
		buf.WriteString("</div>")
		buf.WriteString("</main>")
	}
	buf.WriteString("<script src=\"")
	buf.WriteString(mermaidPath)
	buf.WriteString("\"></script>")
	if katexEnabled {
		buf.WriteString("<script src=\"")
		buf.WriteString(katexJS)
		buf.WriteString("\"></script>")
		buf.WriteString("<script src=\"")
		buf.WriteString(katexAutoRenderJS)
		buf.WriteString("\"></script>")
	}
	buf.WriteString("<script>")
	buf.WriteString("if (window.mermaid) { mermaid.initialize({ startOnLoad: true }); }")
	if katexEnabled {
		buf.WriteString("if (window.renderMathInElement) { renderMathInElement(document.body, { delimiters: [{left: \"$$\", right: \"$$\", display: true}, {left: \"$\", right: \"$\", display: false}] }); }")
	}
	buf.WriteString("</script>")
	buf.WriteString("</body></html>")
	return buf.Bytes()
}
