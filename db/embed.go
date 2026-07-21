// Package dbassets embeds the SQL schema and migrations so the compiled binary
// can initialize a database without the source tree present.
package dbassets

import "embed"

// Migrations holds the ordered migration files (lexicographic filename order).
//
//go:embed migrations/*.sql
var Migrations embed.FS

// Schema holds the full current schema for reference and test setup.
//
//go:embed schema.sql
var Schema string
