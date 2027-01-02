//go:build !webdist

// Package webui exposes the built Vue console so single-file releases can
// serve the SPA without shipping a web/dist directory next to the binary.
package webui

import "io/fs"

// Dist returns nil when the frontend is not embedded; callers fall back to
// server.dist_dir on disk.
func Dist() fs.FS { return nil }
