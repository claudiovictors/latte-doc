
package handler

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"latte-doc/app"
	core "latte-doc/app/Core"
)

var (
	once     sync.Once
	instance *core.App
)

func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		cwd, _ := os.Getwd()
		log.Printf("VERCEL DEBUG - Working directory: %s", cwd)

		for _, path := range []string{
			"docs",
			"views",
			"views/layout/main.html",
			"views/partials/header.html",
			"public/index.html",
			"assets",
		} {
			fullPath := filepath.Join(cwd, path)
			info, err := os.Stat(fullPath)

			if err != nil {
				log.Printf("VERCEL DEBUG - MISSING: %s - %v", path, err)
			} else {
				log.Printf("VERCEL DEBUG - FOUND: %s (dir=%v)", path, info.IsDir())
			}
		}

		instance = app.New()
	})

	instance.Engine.ServeHTTP(w, r)
}
