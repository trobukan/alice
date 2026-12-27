package web

import "embed"

//go:embed templates/*.html assets/* manifest.webmanifest
var Files embed.FS
