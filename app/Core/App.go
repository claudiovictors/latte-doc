package core

import (
	"io/fs"
	"net/http"
	"time"

	"latte-doc/config"

	latte "github.com/claudiovictors/latte-go"
)

// App bundles the Latte HTTP engine with documentation storage,
// Markdown parser, and view renderer.
type App struct {
	Config  config.Config
	Engine  *latte.App
	Storage *Storage
	Parser  *MarkdownParser
	View    *ViewRenderer
}

// NewApp initializes the Latte application and supporting services.
func NewApp(
	cfg config.Config,
	docsFS, viewsFS, publicFS fs.FS,
) *App {
	engine := latte.New(latte.Config{
		ReadTimeout:   10 * time.Second,
		WriteTimeout:  15 * time.Second,
		IdleTimeout:   60 * time.Second,
		DisableBanner: cfg.IsVercel,
	})

	engine.Use(
		latte.Recover(),
		latte.Logger(),
		latte.SecureHeaders(),
	)

	// Vercel serves assets through its static output.
	// Locally, Latte continues serving assets from disk.
	if !cfg.IsVercel {
		engine.Static("/assets", cfg.AssetsDir)
	}

	return &App{
		Config:  cfg,
		Engine:  engine,
		Storage: NewStorage(docsFS),
		Parser:  NewMarkdownParser(),
		View:    NewViewRenderer(viewsFS, publicFS),
	}
}

// RenderHTML renders a page template and writes it as HTML.
func (a *App) RenderHTML(
	ctx *latte.Ctx,
	status int,
	page string,
	data map[string]any,
) {
	htmlOut, err := a.View.Render(page, data)
	if err != nil {
		_ = ctx.Status(http.StatusInternalServerError).
			Text("Erro ao renderizar página: " + err.Error())
		return
	}

	_ = ctx.Status(status).HTML(htmlOut)
}

// Run starts the HTTP server with graceful shutdown.
func (a App) Run() error {
	return a.Engine.ListenWithGracefulShutdown(
		a.Config.Port,
		10*time.Second,
	)
}
