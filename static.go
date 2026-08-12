package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:web
var webFS embed.FS

func staticHandler() http.Handler {
	fsys, _ := fs.Sub(webFS, "web")
	return http.FileServer(http.FS(fsys))
}
