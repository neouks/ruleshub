package api

import (
	"github.com/gin-gonic/gin"
	"ruleshub/internal/api/handler"
	"ruleshub/internal/api/middleware"
	"ruleshub/internal/config"
	"ruleshub/internal/web"
)

func SetupRouter(cfg config.AuthConfig, pocHandler *handler.POCHandler, fingerprintHandler *handler.FingerprintHandler, dictHandler *handler.DictionaryHandler, dashboardHandler *handler.DashboardHandler, taskHandler *handler.TaskHandler, authHandler *handler.AuthHandler, importHandler *handler.ImportHandler) *gin.Engine {
	r := gin.New() // Use New instead of Default to customize logger

	// Apply Middleware
	r.Use(middleware.RequestLogger())
	r.Use(gin.Recovery())
	r.Use(middleware.CORSMiddleware())

	// Health check
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	api := r.Group("/api/v1")
	{
		api.POST("/login", authHandler.Login)
		api.GET("/pocs/:id/share", pocHandler.GetShared)
	}

	// Protected routes
	protected := api.Group("/")
	protected.Use(middleware.JWTAuth(cfg))
	{
		// Dashboard routes
		protected.GET("/dashboard/stats", dashboardHandler.Stats)

		// POC routes
		protected.GET("/pocs", pocHandler.List)
		protected.POST("/pocs", pocHandler.Create)
		protected.POST("/pocs/categories", pocHandler.CreateCategory)
		protected.PUT("/pocs/categories", pocHandler.UpdateCategory)
		protected.DELETE("/pocs/categories", pocHandler.DeleteCategory)
		protected.GET("/pocs/categories", pocHandler.ListCategories)
		protected.GET("/pocs/:id", pocHandler.Get)
		protected.POST("/pocs/:id/share", pocHandler.CreateShare)
		protected.PUT("/pocs/:id", pocHandler.Update)
		protected.DELETE("/pocs/:id", pocHandler.Delete)
		protected.POST("/pocs/test", pocHandler.Test)
		protected.POST("/pocs/import", importHandler.ImportPOCs)
		protected.GET("/pocs/export", importHandler.ExportPOCsLegacyGet)
		protected.POST("/pocs/export", importHandler.ExportPOCs)

		// Fingerprint routes
		protected.GET("/fingerprints", fingerprintHandler.List)
		protected.POST("/fingerprints", fingerprintHandler.Create)
		protected.GET("/fingerprints/:id", fingerprintHandler.Get)
		protected.PUT("/fingerprints/:id", fingerprintHandler.Update)
		protected.DELETE("/fingerprints/:id", fingerprintHandler.Delete)
		protected.POST("/fingerprints/test", fingerprintHandler.Test)
		protected.POST("/fingerprints/import", importHandler.ImportFingerprints)
		protected.GET("/fingerprints/export", importHandler.ExportFingerprints)

		// Dictionary routes
		protected.GET("/dictionaries", dictHandler.List)
		protected.POST("/dictionaries", dictHandler.Create)
		protected.GET("/dictionaries/categories", dictHandler.ListCategories)
		protected.POST("/dictionaries/categories", dictHandler.CreateCategory)
		protected.PUT("/dictionaries/categories", dictHandler.UpdateCategory)
		protected.DELETE("/dictionaries/categories", dictHandler.DeleteCategory)
		protected.GET("/dictionaries/:id", dictHandler.Get)
		protected.PUT("/dictionaries/:id", dictHandler.Update)
		protected.DELETE("/dictionaries/:id", dictHandler.Delete)
		protected.POST("/dictionaries/import", importHandler.ImportDictionaries)
		protected.GET("/dictionaries/export", importHandler.ExportDictionaries)

		// Task routes
		protected.GET("/scans", taskHandler.List)
		protected.POST("/scans", taskHandler.Create)
		protected.GET("/scans/:id", taskHandler.Get)
	}

	registerFrontendRoutes(r, web.Dist())

	return r
}
