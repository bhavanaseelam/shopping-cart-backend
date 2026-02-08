package controllers

import (
	"net/http"

	"shopping-cart/database"
	"shopping-cart/models"

	"github.com/gin-gonic/gin"
)

// Convert cart to order
func CreateOrder(c *gin.Context) {

	// Get token
	token := c.GetHeader("Authorization")

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Token required",
		})
		return
	}

	// Find user
	var user models.User
	database.DB.Where("token = ?", token).First(&user)

	if user.ID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid token",
		})
		return
	}

	// Find user's cart
	var cart models.Cart
	database.DB.Where("user_id = ? AND status = ?", user.ID, "active").First(&cart)

	if cart.ID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "No active cart found",
		})
		return
	}

	// Create order
	order := models.Order{
		UserID: user.ID,
		CartID: cart.ID,
	}

	database.DB.Create(&order)

	// Update cart status
	cart.Status = "completed"
	database.DB.Save(&cart)

	c.JSON(http.StatusOK, gin.H{
		"message":  "Order placed successfully",
		"order_id": order.ID,
	})
}

// List all orders
func GetOrders(c *gin.Context) {
	var orders []models.Order
	database.DB.Find(&orders)
	c.JSON(http.StatusOK, orders)
}
