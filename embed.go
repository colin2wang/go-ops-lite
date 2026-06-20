package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"strings"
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

func serveEmbeddedFiles(handler http.Handler) bool {
	webFS, ok := getWebFS()
	if !ok {
		return false
	}

	log.Println("[INFO] Using embedded web files")

	mux, isMux := handler.(*http.ServeMux)
	if !isMux {
		return false
	}

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}

		if strings.HasPrefix(path, "/api") {
			return
		}

		f, err := webFS.Open(strings.TrimPrefix(path, "/"))
		if err != nil {
			r.URL.Path = "/"
			http.FileServer(webFS).ServeHTTP(w, r)
			return
		}
		f.Close()

		http.FileServer(webFS).ServeHTTP(w, r)
	})

	return true
}
