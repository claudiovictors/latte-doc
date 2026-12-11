package core

import (
	"net/http"
	"time"

	"latte-doc/config"

	latte "github.com/claudiovictors/latte-go"
)

// App bundles the Latte HTTP engine with documentation storage, markdown parser, and view renderer.
type App struct {
	Config  config.Config
	Engine  *latte.App
	Storage *Storage
	Parser  *MarkdownParser
	View    *ViewRenderer
}

// NewApp initializes the Latte application and supporting services.
func NewApp(cfg config.Config) *App {
	engine := latte.New(latte.Config{
		ReadTimeout:   10 * time.Second,
		WriteTimeout:  15 * time.Second,
		IdleTimeout:   60 * time.Second,
		DisableBanner: cfg.IsVercel,
	})

	engine.Use(latte.Recover(), latte.Logger(), latte.SecureHeaders())
	engine.Static("/assets", cfg.AssetsDir)

	return &App{
		Config:  cfg,
		Engine:  engine,
		Storage: NewStorage(cfg.DocsDir),
		Parser:  NewMarkdownParser(),
		View:    NewViewRenderer(cfg.ViewsDir, cfg.PublicDir),
	}
}

// RenderHTML renders a page template and writes it as text/html with status code.
func (a *App) RenderHTML(ctx *latte.Ctx, status int, page string, data map[string]any) {
	htmlOut, err := a.View.Render(page, data)
	if err != nil {
		_ = ctx.Status(http.StatusInternalServerError).Text("Erro ao renderizar página: " + err.Error())
		return
	}
	_ = ctx.Status(status).HTML(htmlOut)
}

// Run starts the HTTP server with graceful shutdown.
func (a *App) Run() error {
	return a.Engine.ListenWithGracefulShutdown(a.Config.Port, 10*time.Second)
}
