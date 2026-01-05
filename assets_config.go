package repowiki

const (
	defaultMermaidCDN     = "https://cdn.jsdelivr.net/npm/mermaid@10/dist/mermaid.min.js"
	defaultKaTeXCDNCSS    = "https://cdn.jsdelivr.net/npm/katex@0.16.9/dist/katex.min.css"
	defaultKaTeXCDNJS     = "https://cdn.jsdelivr.net/npm/katex@0.16.9/dist/katex.min.js"
	defaultKaTeXAutoCDNJS = "https://cdn.jsdelivr.net/npm/katex@0.16.9/dist/contrib/auto-render.min.js"
)

func normalizeAssets(cfg AssetConfig) AssetConfig {
	assets := cfg
	if assets.Mermaid.UseCDN && assets.Mermaid.CDNURL == "" {
		assets.Mermaid.CDNURL = defaultMermaidCDN
	}
	if assets.KaTeX.Enabled && assets.KaTeX.UseCDN {
		if assets.KaTeX.CDN.CSS == "" {
			assets.KaTeX.CDN.CSS = defaultKaTeXCDNCSS
		}
		if assets.KaTeX.CDN.JS == "" {
			assets.KaTeX.CDN.JS = defaultKaTeXCDNJS
		}
		if assets.KaTeX.CDN.AutoRenderJS == "" {
			assets.KaTeX.CDN.AutoRenderJS = defaultKaTeXAutoCDNJS
		}
	}
	return assets
}
