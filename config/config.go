package config

import (
	"os"
	"path/filepath"
)

// Config holds application-wide settings for latte-doc.
type Config struct {
	AppName    string
	AppTagline string
	Port       string
	BaseDir    string
	DocsDir    string
	ViewsDir   string
	PublicDir  string
	AssetsDir  string
	GitHubRepo string
	GitHubURL  string
	SiteURL    string
	IsVercel   bool
}

// Load returns the application configuration, honoring environment overrides.
func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = ":8080"
	}

	baseDir := resolveBaseDir()

	return Config{
		AppName:    "Latte",
		AppTagline: "Framework web minimalista e veloz para Go",
		Port:       port,
		BaseDir:    baseDir,
		DocsDir:    filepath.Join(baseDir, "docs"),
		ViewsDir:   filepath.Join(baseDir, "views"),
		PublicDir:  filepath.Join(baseDir, "public"),
		AssetsDir:  filepath.Join(baseDir, "assets"),
		GitHubRepo: "claudiovictors/latte-go",
		GitHubURL:  "https://github.com/claudiovictors/latte-go",
		SiteURL:    "https://lattego.vercel.app",
		IsVercel:   os.Getenv("VERCEL") != "",
	}
}

// resolveBaseDir locates the project root containing docs/ and views/ in both
// local execution and Vercel serverless environments.

func resolveBaseDir() string {
	candidates := []string{".", "..", "../.."}

	for _, dir := range candidates {
		required := []string{
			"docs",
			"views/layout/main.html",
			"views/partials/header.html",
			"views/partials/footer.html",
			"public/index.html",
			"assets",
		}

		valid := true

		for _, path := range required {
			info, err := os.Stat(filepath.Join(dir, path))
			if err != nil {
				valid = false
				break
			}

			if path == "assets" && !info.IsDir() {
				valid = false
				break
			}
		}

		if valid {
			abs, err := filepath.Abs(dir)
			if err == nil {
				return abs
			}
		}
	}

	return "."
}
