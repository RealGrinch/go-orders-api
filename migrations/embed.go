package migrations

import "embed"

// FS contains SQL migrations applied by goose at process start.
//
//go:embed *.sql
var FS embed.FS
