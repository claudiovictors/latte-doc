package core

import latte "github.com/claudiovictors/latte-go"

// RouteHandlers maps application routes to controller handlers.
type RouteHandlers struct {
	HomeIndex  latte.HandlerFunc
	DocsIndex  latte.HandlerFunc
	DocsShow   latte.HandlerFunc
	DocsSearch latte.HandlerFunc
	NotFound   latte.HandlerFunc
}

// RegisterRoutes attaches all documentation routes onto the Latte engine.
func RegisterRoutes(engine *latte.App, h RouteHandlers) {
	engine.GET("/", h.HomeIndex)
	engine.GET("/docs", h.DocsIndex)
	engine.GET("/docs/:slug", h.DocsShow)
	engine.GET("/search", h.DocsSearch)

	if h.NotFound != nil {
		engine.NotFound(h.NotFound)
	}
}
