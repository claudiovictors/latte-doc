package handler

import (
	"net/http"
	"sync"

	"latte-doc/app"
	core "latte-doc/app/Core"
)

var (
	once     sync.Once
	instance *core.App
)

// Handler is the Vercel Go Serverless Function entrypoint.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		instance = app.New()
	})
	instance.Engine.ServeHTTP(w, r)
}
