package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// DocPage describes a documentation page in the sidebar navigation.
type DocPage struct {
	Slug        string `json:"slug"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Order       int    `json:"order"`
	Description string `json:"description"`
}

// SidebarGroup groups documentation pages by category for the sidebar.
type SidebarGroup struct {
	Category string
	Pages    []DocPage
}

// SearchResult represents a match returned by the documentation search endpoint.
type SearchResult struct {
	Title   string `json:"title"`
	Slug    string `json:"slug"`
	URL     string `json:"url"`
	Excerpt string `json:"excerpt"`
}

// Storage reads documentation markdown files and builds search results.
type Storage struct {
	docsDir string
	pages   []DocPage
}

var validSlugRe = regexp.MustCompile(`^[a-z0-9-]+$`)

// NewStorage creates a Storage instance backed by docsDir.
func NewStorage(docsDir string) *Storage {
	pages := []DocPage{
		{
			Slug:        "index",
			Title:       "Introdução & Instalação",
			Category:    "Primeiros Passos",
			Order:       1,
			Description: "Conheça o framework web Latte para Go, seus princípios e como instalar em segundos.",
		},
		{
			Slug:        "roteamento",
			Title:       "Roteamento",
			Category:    "Fundamentos",
			Order:       2,
			Description: "Rotas HTTP, parâmetros dinâmicos, wildcards, grupos e Radix Tree router.",
		},
		{
			Slug:        "middlewares",
			Title:       "Middlewares",
			Category:    "Fundamentos",
			Order:       3,
			Description: "Middlewares globais, por grupo ou rota e middlewares nativos do Latte.",
		},
		{
			Slug:        "request-response",
			Title:       "Request & Response",
			Category:    "Fundamentos",
			Order:       4,
			Description: "Contexto *latte.Ctx, parâmetros, query strings, formulários, uploads e respostas.",
		},
		{
			Slug:        "api-json",
			Title:       "API JSON",
			Category:    "Guias",
			Order:       5,
			Description: "Construa APIs REST em Go com ctx.JSON, ctx.Map, BindJSON e CORS.",
		},
		{
			Slug:        "arquivos-estaticos",
			Title:       "Arquivos Estáticos",
			Category:    "Guias",
			Order:       6,
			Description: "Sirva assets estáticos, templates HTML e downloads seguros com Latte.",
		},
		{
			Slug:        "error-handling",
			Title:       "Error Handling",
			Category:    "Guias",
			Order:       7,
			Description: "Tratamento centralizado de erros, ErrorHandler, 404 customizado e Recover.",
		},
	}

	return &Storage{
		docsDir: docsDir,
		pages:   pages,
	}
}

// Pages returns all ordered documentation pages.
func (s *Storage) Pages() []DocPage {
	out := make([]DocPage, len(s.pages))
	copy(out, s.pages)
	return out
}

// SidebarGroups returns pages grouped by category while preserving order.
func (s *Storage) SidebarGroups() []SidebarGroup {
	var groups []SidebarGroup
	indexByCat := make(map[string]int)

	for _, p := range s.pages {
		idx, ok := indexByCat[p.Category]
		if !ok {
			idx = len(groups)
			indexByCat[p.Category] = idx
			groups = append(groups, SidebarGroup{Category: p.Category})
		}
		groups[idx].Pages = append(groups[idx].Pages, p)
	}
	return groups
}

// FindPage returns the metadata for a given slug.
func (s *Storage) FindPage(slug string) (DocPage, bool) {
	for _, p := range s.pages {
		if p.Slug == slug {
			return p, true
		}
	}
	return DocPage{}, false
}

// Neighbors returns the previous and next documentation pages relative to slug.
func (s *Storage) Neighbors(slug string) (prev *DocPage, next *DocPage) {
	for i, p := range s.pages {
		if p.Slug == slug {
			if i > 0 {
				pr := s.pages[i-1]
				prev = &pr
			}
			if i < len(s.pages)-1 {
				nx := s.pages[i+1]
				next = &nx
			}
			return prev, next
		}
	}
	return nil, nil
}

// ReadPage loads the raw markdown content for a documentation slug.
func (s *Storage) ReadPage(slug string) (string, error) {
	if !validSlugRe.MatchString(slug) {
		return "", fmt.Errorf("invalid doc slug %q", slug)
	}
	if _, ok := s.FindPage(slug); !ok {
		return "", fmt.Errorf("unknown doc slug %q", slug)
	}
	path := filepath.Join(s.docsDir, slug+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// Search performs a case-insensitive search across all documentation pages.
func (s *Storage) Search(query string) []SearchResult {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return nil
	}

	var results []SearchResult
	for _, page := range s.pages {
		raw, err := s.ReadPage(page.Slug)
		if err != nil {
			continue
		}

		titleMatch := strings.Contains(strings.ToLower(page.Title), q)
		plain := stripMarkdownForSearch(raw)
		lowerPlain := strings.ToLower(plain)
		bodyIdx := strings.Index(lowerPlain, q)

		if !titleMatch && bodyIdx == -1 {
			continue
		}

		excerpt := page.Description
		if bodyIdx != -1 {
			excerpt = buildExcerpt(plain, bodyIdx, len(q))
		}

		url := "/docs/" + page.Slug
		if page.Slug == "index" {
			url = "/docs"
		}

		results = append(results, SearchResult{
			Title:   page.Title,
			Slug:    page.Slug,
			URL:     url,
			Excerpt: excerpt,
		})
	}
	return results
}

func stripMarkdownForSearch(md string) string {
	lines := strings.Split(md, "\n")
	var out []string
	inCode := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			inCode = !inCode
			continue
		}
		if inCode || trimmed == "" || strings.HasPrefix(trimmed, "---") {
			continue
		}
		trimmed = strings.TrimLeft(trimmed, "#>*- ")
		trimmed = strings.ReplaceAll(trimmed, "`", "")
		trimmed = strings.ReplaceAll(trimmed, "**", "")
		out = append(out, trimmed)
	}
	return strings.Join(out, " ")
}

func buildExcerpt(text string, matchByteIdx, queryLen int) string {
	runes := []rune(text)
	// Approximate rune start safely using byte prefix length.
	prefixRunes := len([]rune(text[:matchByteIdx]))
	start := prefixRunes - 45
	if start < 0 {
		start = 0
	}
	end := prefixRunes + queryLen + 95
	if end > len(runes) {
		end = len(runes)
	}
	snippet := strings.TrimSpace(string(runes[start:end]))
	if start > 0 {
		snippet = "..." + snippet
	}
	if end < len(runes) {
		snippet += "..."
	}
	return snippet
}
