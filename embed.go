package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed web/dist/*
var webDistFS embed.FS

func getWebFS() (http.FileSystem, bool) {
	subFS, err := fs.Sub(webDistFS, "web/dist")
	if err != nil {
		return nil, false
	}
	return http.FS(subFS), true
}

func serveEmbeddedFiles(engine *gin.Engine) {
	webFS, ok := getWebFS()
	if !ok {
		log.Println("[WARN] Embedded web files not available")
		return
	}

	log.Println("[INFO] Using embedded web files")

	engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		if strings.HasPrefix(path, "/api") {
			c.Status(http.StatusNotFound)
			return
		}

		f, err := webFS.Open(strings.TrimPrefix(path, "/"))
		if err != nil {
			c.Request.URL.Path = "/"
			http.FileServer(webFS).ServeHTTP(c.Writer, c.Request)
			return
		}
		f.Close()

		http.FileServer(webFS).ServeHTTP(c.Writer, c.Request)
	})
}
