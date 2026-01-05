package repowiki

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	textm "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var linkPrefixKey = parser.NewContextKey()

func newMarkdownRenderer(git GitSource, contentDir string) goldmark.Markdown {
	return goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(
			renderer.WithNodeRenderers(util.Prioritized(&codeBlockRenderer{}, 0)),
		),
		goldmark.WithParserOptions(
			parser.WithASTTransformers(
				util.Prioritized(&linkRewriter{git: git, contentDir: contentDir}, 100),
				util.Prioritized(&headingIDTransformer{}, 200),
			),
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

func renderMarkdown(md goldmark.Markdown, source []byte, linkPrefix string) ([]byte, error) {
	var buf bytes.Buffer
	ctx := parser.NewContext()
	ctx.Set(linkPrefixKey, linkPrefix)
	if err := md.Convert(source, &buf, parser.WithContext(ctx)); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type linkRewriter struct {
	git        GitSource
	contentDir string
}

func (r *linkRewriter) Transform(node *ast.Document, _ textm.Reader, pc parser.Context) {
	linkPrefix, _ := pc.Get(linkPrefixKey).(string)
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		link, ok := n.(*ast.Link)
		if !ok {
			return ast.WalkContinue, nil
		}
		dest := string(link.Destination)
		rewritten, ok := rewriteFileLink(dest, r.git)
		if ok {
			link.Destination = []byte(rewritten)
			return ast.WalkContinue, nil
		}
		if normalized, ok := normalizeWikiLink(dest, r.contentDir); ok {
			link.Destination = []byte(applyLinkPrefix(normalized, linkPrefix))
		}
		return ast.WalkContinue, nil
	})
}

type headingIDTransformer struct{}

func (t *headingIDTransformer) Transform(node *ast.Document, reader textm.Reader, _ parser.Context) {
	source := reader.Source()
	_ = ast.Walk(node, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		heading, ok := n.(*ast.Heading)
		if !ok {
			return ast.WalkContinue, nil
		}
		text := strings.Join(strings.Fields(headingText(heading, source)), " ")
		if text == "" {
			return ast.WalkContinue, nil
		}
		heading.SetAttributeString("id", []byte(text))
		return ast.WalkContinue, nil
	})
}

func headingText(node ast.Node, source []byte) string {
	var buf strings.Builder
	var walk func(ast.Node)
	walk = func(n ast.Node) {
		for child := n.FirstChild(); child != nil; child = child.NextSibling() {
			switch v := child.(type) {
			case *ast.Text:
				buf.Write(v.Segment.Value(source))
			case *ast.String:
				buf.Write(v.Value)
			default:
				walk(child)
			}
		}
	}
	walk(node)
	return buf.String()
}
