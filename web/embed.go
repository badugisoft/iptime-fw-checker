package web

import "embed"

// StaticFS embeds the single-page web UI assets into the binary.
//
//go:embed static/index.html
var StaticFS embed.FS
