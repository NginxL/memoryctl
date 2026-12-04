// Package schema embeds the SQL that memoryctl applies with `init` and
// `vector-init`, so an installed binary does not need the source tree.
package schema

import _ "embed"

// Core is the relational schema (ops_memory.*). It is idempotent.
//
//go:embed schema.sql
var Core string

// Vector is the optional pgvector layer. It needs the `vector` extension.
//
//go:embed vector.sql
var Vector string
