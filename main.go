package main

import (
	"golang-auth/database"
	"golang-auth/models"
	"golang-auth/routes"

	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	database.ConnectDB()

	database.DB.AutoMigrate(&models.User{})

	routes.SetupRoutes(r)

	r.Run(":8080")
}