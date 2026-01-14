package main

import (
	"log"
	"product-inventory/config"
	"product-inventory/handlers"
	"product-inventory/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// initialize the database connection
	db := config.InitDatabase()

	// run auto migration for all our models
	if err := db.AutoMigrate(
		&models.Product{},
		&models.Variant{},
		&models.VariantOption{},
		&models.SubVariant{},
		&models.StockTransaction{},
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}
	log.Println("Database migration completed")

	// setup the gin router with cors
	router := gin.Default()
	router.Use(corsMiddleware())

	// all api routes under /api prefix
	api := router.Group("/api")
	{
		// product endpoints for create and list
		api.POST("/products", handlers.CreateProduct(db))
		api.GET("/products", handlers.ListProducts(db))

		// stock endpoints for add, remove and reports
		api.POST("/stock/add", handlers.AddStock(db))
		api.POST("/stock/remove", handlers.RemoveStock(db))
		api.GET("/stock/report", handlers.GetStockReport(db))
	}

	// simple health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// start the server on port 8056
	log.Println("Server starting on port 8056")
	if err := router.Run(":8056"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// cors middleware to allow requests from our frontend
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}
