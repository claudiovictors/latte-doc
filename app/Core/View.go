package core

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"sync"
	"time"
)

// ViewRenderer compiles and renders HTML templates using embedded files.
type ViewRenderer struct {
	viewsFS  fs.FS
	publicFS fs.FS

	mu    sync.RWMutex
	cache map[string]*template.Template
}

// NewViewRenderer creates a ViewRenderer backed by embedded files.
func NewViewRenderer(viewsFS, publicFS fs.FS) *ViewRenderer {
	return &ViewRenderer{
		viewsFS:  viewsFS,
		publicFS: publicFS,
		cache:    make(map[string]*template.Template),
	}
}

func (v *ViewRenderer) loadTemplate(page string) (*template.Template, error) {
	v.mu.RLock()
	if tmpl, ok := v.cache[page]; ok {
		v.mu.RUnlock()
		return tmpl, nil
	}
	v.mu.RUnlock()

	funcs := template.FuncMap{
		"year": func() int {
			return time.Now().Year()
		},
	}

	tmpl, err := template.New("main.html").
		Funcs(funcs).
		ParseFS(
			v.viewsFS,
			"layout/main.html",
			"partials/header.html",
			"partials/footer.html",
		)
	if err != nil {
		return nil, fmt.Errorf("loading layout templates: %w", err)
	}

	tmpl, err = tmpl.ParseFS(v.publicFS, page)
	if err != nil {
		return nil, fmt.Errorf("loading public page %q: %w", page, err)
	}

	v.mu.Lock()
	v.cache[page] = tmpl
	v.mu.Unlock()

	return tmpl, nil
}

// Render executes the named public page inside the main layout.
func (v *ViewRenderer) Render(page string, data map[string]any) (string, error) {
	tmpl, err := v.loadTemplate(page)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer

	if err := tmpl.ExecuteTemplate(&buf, "layout", data); err != nil {
		return "", fmt.Errorf("render %q: %w", page, err)
	}

	return buf.String(), nil
}
