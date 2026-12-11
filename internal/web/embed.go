package web

import "embed"

// FS holds all templates and static assets embedded into the binary at compile
// time. Embedding makes the binary fully self-contained — no loose files needed.

//go:embed templates static
var FS embed.FS
