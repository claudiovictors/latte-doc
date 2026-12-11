package views

import "embed"

// Files contains the application layouts and partials.
//
//go:embed layout/*.html partials/*.html
var Files embed.FS
