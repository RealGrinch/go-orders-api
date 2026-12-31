package api

import "embed"

//go:embed openapi.yaml docs/index.html
var FS embed.FS
