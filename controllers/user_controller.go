package controllers

import (
	"net/http"
	"math/rand"
	"strconv"

	"shopping-cart/database"
	"shopping-cart/models"

	"github.com/gin-gonic/gin"
)

func CreateUser(c *gin.Context) {
	var user models.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	database.DB.Create(&user)
	c.JSON(http.StatusOK, user)
}

func LoginUser(c *gin.Context) {
	var input models.User
	var user models.User

	c.ShouldBindJSON(&input)

	database.DB.Where(
		"username = ? AND password = ?",
		input.Username,
		input.Password,
	).First(&user)

	if user.ID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid username or password",
		})
		return
	}

	token := strconv.Itoa(rand.Int())
	user.Token = token
	database.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"token": token,
	})
}
