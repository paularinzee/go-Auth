package routes

import (
	"github.com/paularinzee/go-authentication/controllers"
	"github.com/paularinzee/go-authentication/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	router.POST("/signup", controllers.Signup())
	router.POST("/login", controllers.Login())

	protected := router.Group("/")
	protected.Use(middleware.Authenticate())
	{
		protected.GET("/users", controllers.GetUsers())
		protected.GET("/user/:id", controllers.GetUser())
	}

}
