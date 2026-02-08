package controllers

import (
	"net/http"

	"shopping-cart/database"
	"shopping-cart/models"

	"github.com/gin-gonic/gin"
)

// Add item to cart (create cart if not exists)
func AddToCart(c *gin.Context) {

	// Get token from header
	token := c.GetHeader("Authorization")

	if token == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Token required",
		})
		return
	}

	// Find user using token
	var user models.User
	database.DB.Where("token = ?", token).First(&user)

	if user.ID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid token",
		})
		return
	}

	// Input item_id
	var input struct {
		ItemID uint `json:"item_id"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if cart already exists
	var cart models.Cart
	database.DB.Where("user_id = ?", user.ID).First(&cart)

	// If no cart, create one
	if cart.ID == 0 {
		cart = models.Cart{
			UserID: user.ID,
			Status: "active",
		}
		database.DB.Create(&cart)
	}

	// Add item to cart
	cartItem := models.CartItem{
		CartID: cart.ID,
		ItemID: input.ItemID,
	}

	database.DB.Create(&cartItem)

	c.JSON(http.StatusOK, gin.H{
		"message": "Item added to cart",
		"cart_id": cart.ID,
	})
}

// List all carts
func GetCarts(c *gin.Context) {
	var carts []models.Cart
	database.DB.Find(&carts)
	c.JSON(http.StatusOK, carts)
}
