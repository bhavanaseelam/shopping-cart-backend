package main

import (
	"shopping-cart/database"
	"shopping-cart/models"
	"shopping-cart/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDatabase()

	database.DB.AutoMigrate(
		&models.User{},
		&models.Item{},
		&models.Cart{},
		&models.CartItem{},
		&models.Order{},
	)

	r := gin.Default()

	// ✅ CORS FIX
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	routes.RegisterRoutes(r)

	r.Run(":8080")
}
