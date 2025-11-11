package routes

import (
	"go-backend/controllers"
	"go-backend/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	// Public routes
	r.POST("/register", controllers.Register)
	r.POST("/login", controllers.Login)

	protected := r.Group("/api")
	protected.Use(middlewares.AuthMiddleware())
	protected.GET("/users", controllers.GetUsers)
	protected.POST("/users", controllers.CreateUser)
}
