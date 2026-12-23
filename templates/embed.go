package templates

import "embed"

//go:embed all:project all:module all:database
var FS embed.FS
