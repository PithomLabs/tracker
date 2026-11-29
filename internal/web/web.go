// Package web embeds the built GEA dashboard for serving.
package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var dist embed.FS

// DistFS returns the dashboard file tree (empty until webui is built).
func DistFS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		return dist
	}
	return sub
}
