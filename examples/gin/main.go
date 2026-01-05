package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	repowiki "github.com/nerdneilsfield/go-embed-qorder-wiki"
	ginadapter "github.com/nerdneilsfield/go-embed-qorder-wiki/adapters/gin"
)

//go:embed repowiki/**
var wikiFS embed.FS

func main() {
	sub, err := fs.Sub(wikiFS, "repowiki/zh")
	if err != nil {
		log.Fatalf("failed to sub fs: %v", err)
	}

	h, err := repowiki.New(repowiki.Config{
		FS:         sub,
		Root:       ".",
		ContentDir: "content",
		Home:       "项目概述.md",
		Git: repowiki.GitSource{
			RepoURL: "https://github.com/nerdneilsfield/RSSHub-Gateway",
			Ref:     "master",
		},
		Assets: repowiki.AssetConfig{
			KaTeX: repowiki.KaTeXConfig{
				Enabled: true,
			},
		},
	})
	if err != nil {
		log.Fatalf("failed to create handler: %v", err)
	}

	router := gin.Default()
	router.GET("/wiki/*any", ginadapter.Wrap(h, "/wiki"))
	router.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/wiki/")
	})

	if err := router.Run(":18088"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
