package api

import (
	"io/fs"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

func registerFrontendRoutes(r *gin.Engine, frontendFS fs.FS) {
	if frontendFS == nil {
		return
	}

	fileServer := http.FileServer(http.FS(frontendFS))
	hasIndex := fsFileExists(frontendFS, "index.html")

	r.NoRoute(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			c.JSON(http.StatusNotFound, gin.H{"error": "route not found"})
			return
		}
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}
		if !hasIndex {
			c.String(http.StatusNotFound, "frontend assets are not embedded; run `make build` to package the web UI")
			return
		}

		requestPath := strings.TrimPrefix(path.Clean(c.Request.URL.Path), "/")
		if requestPath != "." && fsFileExists(frontendFS, requestPath) {
			if strings.HasPrefix(requestPath, "assets/") {
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
			}
			c.Request.URL.Path = "/" + requestPath
			fileServer.ServeHTTP(c.Writer, c.Request)
			return
		}
		if isStaticAssetRequest(requestPath) {
			c.Status(http.StatusNotFound)
			return
		}

		serveFrontendIndex(c, frontendFS)
	})
}

func serveFrontendIndex(c *gin.Context, root fs.FS) {
	content, err := fs.ReadFile(root, "index.html")
	if err != nil {
		c.String(http.StatusNotFound, "frontend index.html not found")
		return
	}
	c.Header("Cache-Control", "no-cache")
	c.Data(http.StatusOK, "text/html; charset=utf-8", content)
}

func isStaticAssetRequest(requestPath string) bool {
	return strings.HasPrefix(requestPath, "assets/") || path.Ext(requestPath) != ""
}

func fsFileExists(root fs.FS, name string) bool {
	if name == "" || name == "." {
		return false
	}

	file, err := root.Open(name)
	if err != nil {
		return false
	}
	defer file.Close()

	info, err := file.Stat()
	return err == nil && !info.IsDir()
}
