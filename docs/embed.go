package docs

import "embed"

// Files contains all documentation Markdown files.
//
//go:embed *.md
var Files embed.FS
