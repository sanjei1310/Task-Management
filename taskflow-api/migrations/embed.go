package migrations

import "embed"

// FS embeds all SQL migration files so they can be executed regardless of working directory.
//
//go:embed *.sql
var FS embed.FS
