// Package migrations embeds the goose SQL migrations. 00001 is generated from docs/architecture/SCHEMA.sql;
// from Sprint 1 onwards these files are the source of truth.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
