package controllers

import (
	"net/http"

	core "latte-doc/app/Core"
	"latte-doc/config"

	latte "github.com/claudiovictors/latte-go"
)

// HomeController serves the landing page.
type HomeController struct {
	app *core.App
	cfg config.Config
}

// NewHomeController creates a HomeController.
func NewHomeController(app *core.App, cfg config.Config) *HomeController {
	return &HomeController{app: app, cfg: cfg}
}

// Index renders the clean minimalist Latte landing page.
func (h *HomeController) Index(ctx *latte.Ctx) {
	h.app.RenderHTML(ctx, http.StatusOK, "index.html", latte.Map{
		"Title":        "Latte Framework Web Minimalista em Go",
		"Description":  "Latte é um framework web rápido, limpo e minimalista para Go, com Radix Tree router, contexto em pool, middlewares nativos e zero bloat.",
		"CanonicalURL": h.cfg.SiteURL + "/",
		"OGImageURL":   h.cfg.SiteURL + "/assets/images/mascot.png",
		"IsDocs":       false,
		"ActiveNav":    "home",
		"GitHubRepo":   h.cfg.GitHubRepo,
		"GitHubURL":    h.cfg.GitHubURL,
	})
}
