package main

import (
	"embed"
	"io/fs"
	"log"

	fiberadapter "github.com/nerdneilsfield/go-embed-qorder-wiki/adapters/fiber"
	"github.com/nerdneilsfield/go-embed-qorder-wiki"
	"github.com/gofiber/fiber/v2"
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

	app := fiber.New()
	app.All("/wiki/*", fiberadapter.Wrap(h, "/wiki"))
	app.Get("/", func(c *fiber.Ctx) error {
		return c.Redirect("/wiki/", fiber.StatusFound)
	})

	if err := app.Listen(":8081"); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
