package repowiki

import "bytes"

func renderPage(body []byte, assetPrefix string) []byte {
	cssPath := assetPrefix + "_assets/wiki.css"
	mermaidPath := assetPrefix + "_assets/mermaid.min.js"

	var buf bytes.Buffer
	buf.WriteString("<!doctype html>")
	buf.WriteString("<html lang=\"en\">")
	buf.WriteString("<head>")
	buf.WriteString("<meta charset=\"utf-8\" />")
	buf.WriteString("<meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" />")
	buf.WriteString("<link rel=\"stylesheet\" href=\"")
	buf.WriteString(cssPath)
	buf.WriteString("\" />")
	buf.WriteString("</head>")
	buf.WriteString("<body>")
	buf.WriteString("<main>")
	buf.Write(body)
	buf.WriteString("</main>")
	buf.WriteString("<script src=\"")
	buf.WriteString(mermaidPath)
	buf.WriteString("\"></script>")
	buf.WriteString("<script>")
	buf.WriteString("if (window.mermaid) { mermaid.initialize({ startOnLoad: true }); }")
	buf.WriteString("</script>")
	buf.WriteString("</body></html>")
	return buf.Bytes()
}
