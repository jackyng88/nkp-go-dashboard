package assets

import "embed"

// FS contains the embedded web assets (templates and static files).
//
//go:embed web/templates web/static
var FS embed.FS
