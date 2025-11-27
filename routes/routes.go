package routes

import (
	"inventory-mgt-system/controllers"
	"inventory-mgt-system/middlewares"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine, productController *controllers.ProductController) {
	router.GET("/products", productController.GetAllProducts)
	router.GET("/products/:id", productController.GetProductByID)

	protected := router.Group("/")
	protected.Use(middlewares.AuthMiddleware())
	{
		protected.POST("/products", productController.CreateProduct)
		protected.PUT("/products/:id", productController.UpdateProduct)
		protected.DELETE("/products/:id", productController.DeleteProduct)
	}
}
