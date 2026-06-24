package controllers

import (
	"net/http"
	"os"
	"path/filepath"

	beego "github.com/beego/beego/v2/server/web"
)

var distDir string

func RegisterSPAFallback(dir string) {
	distDir = dir
	beego.ErrorHandler("404", func(rw http.ResponseWriter, r *http.Request) {
		// Only serve index.html for non-API routes
		if len(r.URL.Path) >= 4 && r.URL.Path[:4] == "/api" {
			http.NotFound(rw, r)
			return
		}
		// Check if file exists in dist directory
		fsPath := filepath.Join(distDir, r.URL.Path)
		if _, err := os.Stat(fsPath); os.IsNotExist(err) {
			http.ServeFile(rw, r, filepath.Join(distDir, "index.html"))
		} else {
			http.ServeFile(rw, r, fsPath)
		}
	})
}
