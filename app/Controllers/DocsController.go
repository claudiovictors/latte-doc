package controllers

import (
	"net/http"

	core "latte-doc/app/Core"
	"latte-doc/config"

	latte "github.com/claudiovictors/latte-go"
)

// DocsController serves documentation pages and search queries.
type DocsController struct {
	app *core.App
	cfg config.Config
}

// NewDocsController creates a DocsController.
func NewDocsController(app *core.App, cfg config.Config) *DocsController {
	return &DocsController{app: app, cfg: cfg}
}

// Index renders the main introduction documentation page (/docs).
func (d *DocsController) Index(ctx *latte.Ctx) {
	d.renderDocPage(ctx, "index")
}

// Show renders a specific documentation page (/docs/:slug).
func (d *DocsController) Show(ctx *latte.Ctx) {
	slug := ctx.Param("slug", "index")
	d.renderDocPage(ctx, slug)
}

func (d *DocsController) renderDocPage(ctx *latte.Ctx, slug string) {
	page, ok := d.app.Storage.FindPage(slug)
	if !ok {
		d.NotFound(ctx)
		return
	}

	raw, err := d.app.Storage.ReadPage(slug)
	if err != nil {
		d.NotFound(ctx)
		return
	}

	htmlContent := d.app.Parser.Parse(raw)
	toc := d.app.Parser.ExtractTOC(raw)
	groups := d.app.Storage.SidebarGroups()
	prevPage, nextPage := d.app.Storage.Neighbors(slug)
	canonicalURL := d.cfg.SiteURL + "/docs"
	if slug != "index" {
		canonicalURL += "/" + slug
	}

	d.app.RenderHTML(ctx, http.StatusOK, "docs.html", latte.Map{
		"Title":         page.Title + " — Documentação Latte",
		"Description":   page.Description,
		"CanonicalURL":  canonicalURL,
		"OGImageURL":    d.cfg.SiteURL + "/assets/images/mascot.png",
		"IsDocs":        true,
		"ActiveNav":     "docs",
		"GitHubRepo":    d.cfg.GitHubRepo,
		"GitHubURL":     d.cfg.GitHubURL,
		"SidebarGroups": groups,
		"CurrentPage":   page,
		"CurrentSlug":   slug,
		"ContentHTML":   htmlContent,
		"TOC":           toc,
		"PrevPage":      prevPage,
		"NextPage":      nextPage,
	})
}

// Search returns JSON search results for GET /search?q=...
func (d *DocsController) Search(ctx *latte.Ctx) {
	query := ctx.Query("q")
	results := d.app.Storage.Search(query)
	if results == nil {
		results = []core.SearchResult{}
	}
	_ = ctx.JSON(http.StatusOK, latte.Map{
		"query":   query,
		"results": results,
	})
}

// NotFound renders a clean 404 documentation page when a route or slug is missing.
func (d *DocsController) NotFound(ctx *latte.Ctx) {
	groups := d.app.Storage.SidebarGroups()
	d.app.RenderHTML(ctx, http.StatusNotFound, "docs.html", latte.Map{
		"Title":         "Página não encontrada — Documentação Latte",
		"Description":   "A página de documentação solicitada não foi encontrada.",
		"Robots":        "noindex, nofollow",
		"OGImageURL":    d.cfg.SiteURL + "/assets/images/mascot.png",
		"IsDocs":        true,
		"ActiveNav":     "docs",
		"GitHubRepo":    d.cfg.GitHubRepo,
		"GitHubURL":     d.cfg.GitHubURL,
		"SidebarGroups": groups,
		"CurrentPage": core.DocPage{
			Slug:     "404",
			Title:    "Página não encontrada",
			Category: "404",
		},
		"CurrentSlug": "",
		"ContentHTML": `<p>A página solicitada não existe. Escolha um tópico no menu lateral ou volte para a <a href="/docs">introdução da documentação</a>.</p>`,
		"TOC":         []core.TocItem{},
		"PrevPage":    nil,
		"NextPage":    nil,
	})
}
