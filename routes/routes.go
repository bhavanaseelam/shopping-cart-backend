package routes

import (
	"github.com/gin-gonic/gin"
	"shopping-cart/controllers"
)


func RegisterRoutes(r *gin.Engine) {

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server is running",
		})
	})

	// User routes
	r.POST("/users", controllers.CreateUser)
	r.POST("/users/login", controllers.LoginUser)

	// Item routes
	r.POST("/items", controllers.CreateItem)
	r.GET("/items", controllers.GetItems)

		// Cart routes
	r.POST("/carts", controllers.AddToCart)
	r.GET("/carts", controllers.GetCarts)

		// Order routes
	r.POST("/orders", controllers.CreateOrder)
	r.GET("/orders", controllers.GetOrders)


}
