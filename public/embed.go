package public

import "embed"

// Files contains the public HTML pages.
//
//go:embed *.html
var Files embed.FS
