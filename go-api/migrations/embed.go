package migrations

import _ "embed"

// Schema creates the tables. It is safe to run more than once.
//
//go:embed 001_init.sql
var Schema string
