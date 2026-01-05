package repowiki

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	textm "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

func newMarkdownRenderer(git GitSource) goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(
			renderer.WithNodeRenderers(util.Prioritized(&codeBlockRenderer{}, 0)),
		),
		goldmark.WithParserOptions(
			parser.WithASTTransformers(util.Prioritized(&linkRewriter{git: git}, 100)),
		),
	)
}

type codeBlockRenderer struct{}

func (r *codeBlockRenderer) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindFencedCodeBlock, r.renderFencedCodeBlock)
	reg.Register(ast.KindCodeBlock, r.renderCodeBlock)
}

func (r *codeBlockRenderer) renderFencedCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	block := node.(*ast.FencedCodeBlock)
	language := string(block.Language(source))
	if language == "mermaid" {
		_, _ = w.WriteString("<pre class=\"mermaid\">")
		writeCodeLines(w, block.Lines(), source)
		_, _ = w.WriteString("</pre>")
		return ast.WalkSkipChildren, nil
	}

	_, _ = w.WriteString("<pre><code")
	if language != "" {
		_, _ = w.WriteString(" class=\"language-")
		_, _ = w.Write(util.EscapeHTML([]byte(language)))
		_, _ = w.WriteString("\"")
	}
	_, _ = w.WriteString(">")
	writeCodeLines(w, block.Lines(), source)
	_, _ = w.WriteString("</code></pre>")
	return ast.WalkSkipChildren, nil
}

func (r *codeBlockRenderer) renderCodeBlock(w util.BufWriter, source []byte, node ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkContinue, nil
	}

	block := node.(*ast.CodeBlock)
	_, _ = w.WriteString("<pre><code>")
	writeCodeLines(w, block.Lines(), source)
	_, _ = w.WriteString("</code></pre>")
	return ast.WalkSkipChildren, nil
}

func writeCodeLines(w util.BufWriter, lines *textm.Segments, source []byte) {
	for i := 0; i < lines.Len(); i++ {
		segment := lines.At(i)
		_, _ = w.Write(util.EscapeHTML(segment.Value(source)))
	}
}

func renderMarkdown(md goldmark.Markdown, source []byte) ([]byte, error) {
	var buf bytes.Buffer
	if err := md.Convert(source, &buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type linkRewriter struct {
	git GitSource
}

func (r *linkRewriter) Transform(node *ast.Document, reader textm.Reader, pc parser.Context) {
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		link, ok := n.(*ast.Link)
		if !ok {
			return ast.WalkContinue, nil
		}
		rewritten, ok := rewriteFileLink(string(link.Destination), r.git)
		if ok {
			link.Destination = []byte(rewritten)
		}
		return ast.WalkContinue, nil
	})
}
