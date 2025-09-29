package routes

import (
	"project-buku/controllers"
	"project-buku/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/users/login", controllers.Login)

		cat := api.Group("/categories", middlewares.JWTAuth())
		{
			cat.GET("", controllers.GetCategories)
			cat.POST("", controllers.CreateCategory)
			cat.GET("/:id", controllers.GetCategoryByID)
			cat.DELETE("/:id", controllers.DeleteCategory)
			cat.GET("/:id/books", controllers.GetBooksByCategory)
		}

		book := api.Group("/books", middlewares.JWTAuth())
		{
			book.GET("", controllers.GetBooks)
			book.POST("", controllers.CreateBook)
			book.GET("/:id", controllers.GetBookByID)
			book.DELETE("/:id", controllers.DeleteBook)
		}
	}

	return r
}
