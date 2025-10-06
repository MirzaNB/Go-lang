// src/routes.go
package routes

import (
	"new/src/v1/routes/album_routes"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the routes for the application
func SetupRoutes(router *gin.Engine) {
	// API routes
	album_routes.AlbumRoutes(router)
}
