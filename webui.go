package webui

import "embed"

//go:embed index.html monitor config features public locale vendor.json
var FS embed.FS
