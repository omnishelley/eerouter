//go:build webdist

// Package webui exposes the built Vue console so single-file releases can
// serve the SPA without shipping a web/dist directory next to the binary.
package webui

import (
	"embed"
	"io/fs"
)

// dist is populated by `make sync-web-dist` (or the Docker build) from
// web/dist before compiling with -tags webdist.
//
//go:embed all:dist
var distFS embed.FS

// Dist returns the embedded frontend build rooted at dist, or nil when the
// build does not contain an index.html.
func Dist() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		return nil
	}
	if info, err := fs.Stat(sub, "index.html"); err != nil || info.IsDir() {
		return nil
	}
	return sub
}
