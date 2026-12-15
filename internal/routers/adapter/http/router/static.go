package router

import (
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/retail-ai-inc/beanq/v4/helper/bgzip"
)

func (router *Router) RegisterStatic(assets fs.FS, modFiles map[string]time.Time) {
	uiFS, uiFSErr := fs.Sub(assets, "ui")
	var staticHandler http.Handler
	if uiFSErr == nil {
		staticHandler = http.FileServer(http.FS(uiFS))
	}
	serveStatic := func(w http.ResponseWriter, r *http.Request) {
		if uiFSErr != nil {
			http.Error(w, "static files error", http.StatusInternalServerError)
			return
		}

		assetPath := r.URL.Path
		if assetPath == "/" {
			assetPath = "/index.html"
		}
		_, err := fs.Stat(uiFS, strings.TrimLeft(assetPath, "/"))
		if err != nil {
			http.Error(w, "Not Found", http.StatusNotFound)
			return
		}

		modTime, ok := modFiles[assetPath]
		if !ok {
			http.Error(w, "static file metadata missing", http.StatusInternalServerError)
			return
		}
		lastModified := modTime.UTC().Format(http.TimeFormat)
		etag := fmt.Sprintf("\"%d\"", modTime.UnixNano())
		w.Header().Set("Last-Modified", lastModified)
		w.Header().Set("ETag", etag)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if assetPath == "/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600, must-revalidate")
		}

		if ifNoneMatch := r.Header.Get("If-None-Match"); ifNoneMatch != "" {
			if ifNoneMatch == etag {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		} else if ifModifiedSince := r.Header.Get("If-Modified-Since"); ifModifiedSince != "" {
			ifModifiedSinceTime, err := http.ParseTime(ifModifiedSince)
			if err == nil && !modTime.After(ifModifiedSinceTime.Add(time.Second)) {
				w.WriteHeader(http.StatusNotModified)
				return
			}
		}

		extension := strings.ToLower(path.Ext(assetPath))
		if !bgzip.MatchGzipEncoding(r) || (extension != ".js" && extension != ".vue") {
			staticHandler.ServeHTTP(w, r)
			return
		}

		gz, err := bgzip.NewGzipResponseWriter(w)
		if err != nil {
			http.Error(w, "gzip initialization error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Vary", "Accept-Encoding")
		defer gz.Close()

		staticHandler.ServeHTTP(gz, r)
	}
	router.Public("GET /", serveStatic)
	router.Public("GET /src/layout/main.vue", serveStatic)
	router.Public("GET /src/pages/login.vue", serveStatic)
	router.Account("GET /src/{path...}", serveStatic)
}
