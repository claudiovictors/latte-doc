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
		IsVercel:   os.Getenv("VERCEL") != "",
	}
}

// resolveBaseDir locates the project root containing docs/ and views/ in both
// local execution and Vercel serverless environments.
func resolveBaseDir() string {
	candidates := []string{".", "..", "../.."}
	for _, dir := range candidates {
		if info, err := os.Stat(filepath.Join(dir, "docs")); err == nil && info.IsDir() {
			return dir
		}
	}
	return "."
}
