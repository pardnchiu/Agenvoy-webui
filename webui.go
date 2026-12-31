package webui

import (
	"bytes"
	"embed"
)

//go:embed index.html monitor config features public locale vendor.json
var FS embed.FS

type Option struct {
	EnableLine bool
}

func Render(page []byte, option Option) []byte {
	if !option.EnableLine {
		return page
	}
	return bytes.Replace(page, []byte("<html "), []byte(`<html data-enable-line="true" `), 1)
}
