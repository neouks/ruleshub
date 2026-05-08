package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var embeddedDist embed.FS

func Dist() fs.FS {
	dist, err := fs.Sub(embeddedDist, "dist")
	if err != nil {
		return embeddedDist
	}
	return dist
}
