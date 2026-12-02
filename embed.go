package main

import (
	"embed"
	"io/fs"

	"goravel/app/inertia"
)

//go:embed all:resources/inertia
var viewsFS embed.FS

//go:embed all:public/build
var buildFS embed.FS

func init() {
	subBuild, _ := fs.Sub(buildFS, "public/build")
	inertia.SetEmbeddedFS(viewsFS, subBuild)
}
