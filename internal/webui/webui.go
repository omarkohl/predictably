// Package webui embeds the frontend build that Vite writes to dist/app.
package webui

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

func FS() (fs.FS, error) {
	sub, err := fs.Sub(dist, "dist/app")
	if err != nil {
		return nil, fmt.Errorf("open dist/app: %w", err)
	}
	return sub, nil
}
