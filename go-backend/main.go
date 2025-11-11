package main

import (
	"go-backend/database"
	"go-backend/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	database.Connect()

	routes.RegisterRoutes(r)

	r.Run(":8000")
}
