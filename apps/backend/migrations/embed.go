package migrations

import "embed"

// FS embeds SQL up/down migration files so the server can apply or reset migrations.
//
//go:embed *.sql
var FS embed.FS
