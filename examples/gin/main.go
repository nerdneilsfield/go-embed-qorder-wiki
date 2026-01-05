package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"

	ginadapter "github.com/nerdneilsfield/go-embed-qorder-wiki/adapters/gin"
	"github.com/nerdneilsfield/go-embed-qorder-wiki"
	"github.com/gin-gonic/gin"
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
			Ref:     "main",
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

	if err := router.Run(":8080"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
