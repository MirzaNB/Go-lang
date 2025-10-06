// src/routes.go
package album_routes

import (
	"new/src/v1/controllers"

	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all the routes for the application
func AlbumRoutes(router *gin.Engine) {
	// API routes
	router.GET("/albums", controllers.GetAlbums)
	router.GET("/albums/:id", controllers.GetAlbumByID)
	router.POST("/albums", controllers.PostAlbums)
}
