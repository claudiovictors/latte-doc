package app

import (
	controllers "latte-doc/app/Controllers"
	core "latte-doc/app/Core"
	"latte-doc/config"

	embeddedDocs "latte-doc/docs"
	embeddedPublic "latte-doc/public"
	embeddedViews "latte-doc/views"
)

// New builds and wires the complete Latte documentation application.
func New() *core.App {
	cfg := config.Load()

	application := core.NewApp(
		cfg,
		embeddedDocs.Files,
		embeddedViews.Files,
		embeddedPublic.Files,
	)

	homeCtrl := controllers.NewHomeController(application, cfg)
	docsCtrl := controllers.NewDocsController(application, cfg)

	core.RegisterRoutes(application.Engine, core.RouteHandlers{
		HomeIndex:  homeCtrl.Index,
		DocsIndex:  docsCtrl.Index,
		DocsShow:   docsCtrl.Show,
		DocsSearch: docsCtrl.Search,
		NotFound:   docsCtrl.NotFound,
	})

	return application
}
