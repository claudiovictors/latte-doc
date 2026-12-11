package core

import (
	"bytes"
	"fmt"
	"html/template"
	"path/filepath"
	"sync"
	"time"
)

// ViewRenderer compiles and renders HTML templates with layout and partials.
type ViewRenderer struct {
	viewsDir  string
	publicDir string
	mu        sync.RWMutex
	cache     map[string]*template.Template
}

// NewViewRenderer creates a ViewRenderer for the given views and public directories.
func NewViewRenderer(viewsDir, publicDir string) *ViewRenderer {
	return &ViewRenderer{
		viewsDir:  viewsDir,
		publicDir: publicDir,
		cache:     make(map[string]*template.Template),
	}
}

func (v *ViewRenderer) loadTemplate(page string) (*template.Template, error) {
	v.mu.RLock()
	if t, ok := v.cache[page]; ok {
		v.mu.RUnlock()
		return t, nil
	}
	v.mu.RUnlock()

	funcs := template.FuncMap{
		"year": func() int {
			return time.Now().Year()
		},
	}

	files := []string{
		filepath.Join(v.viewsDir, "layout", "main.html"),
		filepath.Join(v.viewsDir, "partials", "header.html"),
		filepath.Join(v.viewsDir, "partials", "footer.html"),
		filepath.Join(v.publicDir, page),
	}

	tmpl, err := template.New("main.html").Funcs(funcs).ParseFiles(files...)
	if err != nil {
		return nil, fmt.Errorf("view %q: %w", page, err)
	}

	v.mu.Lock()
	v.cache[page] = tmpl
	v.mu.Unlock()
	return tmpl, nil
}

// Render executes the named public page inside the main layout and returns HTML.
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
