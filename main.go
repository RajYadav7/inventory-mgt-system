package main

import (
	"log"
	"os"

	"inventory-mgt-system/controllers"
	"inventory-mgt-system/repositories"
	"inventory-mgt-system/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}
}

func main() {
	router := gin.Default()

	repo := repositories.NewProductRepository(
		os.Getenv("SUPABASE_URL"),
		os.Getenv("SUPABASE_ANON_KEY"),
		os.Getenv("SUPABASE_SERVICE_ROLE_KEY"),
	)

	productController := controllers.NewProductController(repo)

	routes.SetupRoutes(router, productController)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on port %s\n", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}
