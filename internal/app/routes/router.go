package routes

import (
	"gin-api/internal/app/controllers" // Sesuaikan

	"github.com/gin-gonic/gin"
)

// SetupRouter mengatur semua rute aplikasi
func SetupRouter(router *gin.Engine, bookController *controllers.BookController) {
	v1 := router.Group("/api/v1")
	{
		bookRoutes := v1.Group("/books")
		{
			bookRoutes.POST("/", bookController.CreateBook)
			bookRoutes.GET("/", bookController.GetBooks)
			bookRoutes.GET("/:id", bookController.GetBookByID)
			bookRoutes.PUT("/:id", bookController.UpdateBook)
			bookRoutes.DELETE("/:id", bookController.DeleteBook)
		}
	}
}