// Package web serves the compiled frontend bundle embedded in the binary.
package web

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// static contains the generated Vite bundle. Its .gitkeep file lets the Go
// package compile before a frontend build has been made.
//
//go:embed all:static
var static embed.FS

// Handler returns a same-origin SPA handler. API routes should be registered
// before this handler by the application server.
func Handler() http.Handler {
	files, err := fs.Sub(static, "static")
	if err != nil {
		panic(err)
	}

	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodGet && request.Method != http.MethodHead {
			http.NotFound(response, request)
			return
		}
		if strings.HasPrefix(request.URL.Path, "/api/") {
			http.NotFound(response, request)
			return
		}

		requestedPath := strings.TrimPrefix(path.Clean(request.URL.Path), "/")
		if requestedPath == "." {
			requestedPath = ""
		}

		if requestedPath != "" {
			staticPath := path.Join("generated", requestedPath)
			if _, err := fs.Stat(files, staticPath); err == nil {
				setCacheControl(response, requestedPath)
				serveFile(response, request, files, staticPath)
				return
			}
		}

		if _, err := fs.Stat(files, "generated/index.html"); err != nil {
			http.Error(response, "frontend bundle has not been built; run npm run build in frontend/", http.StatusServiceUnavailable)
			return
		}

		response.Header().Set("Cache-Control", "no-cache")
		serveFile(response, request, files, "generated/index.html")
	})
}

func serveFile(response http.ResponseWriter, request *http.Request, files fs.FS, filename string) {
	file, err := files.Open(filename)
	if err != nil {
		http.NotFound(response, request)
		return
	}
	defer file.Close()

	reader, ok := file.(interface {
		io.Reader
		io.Seeker
	})
	if !ok {
		http.Error(response, "embedded frontend asset is not readable", http.StatusInternalServerError)
		return
	}
	http.ServeContent(response, request, path.Base(filename), time.Time{}, reader)
}

func setCacheControl(response http.ResponseWriter, requestedPath string) {
	if strings.HasPrefix(requestedPath, "assets/") {
		response.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	if requestedPath == "sw.js" || requestedPath == "registerSW.js" || requestedPath == "manifest.webmanifest" {
		response.Header().Set("Cache-Control", "no-cache")
	}
}
