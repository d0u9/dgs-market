// Package web holds the built page, embedded in the binary. `npm run build` in
// this directory makes it; without that the server has no page.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// Files returns the page's files.
func Files() (fs.FS, error) { return fs.Sub(dist, "dist") }
