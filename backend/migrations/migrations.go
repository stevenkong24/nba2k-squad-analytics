// Package migrations embeds the goose migrations so tests can apply them.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
