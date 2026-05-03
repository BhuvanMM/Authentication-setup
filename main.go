package main

import (
	"jwt-auth/routes"
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

func main(){
	port := os.Getenv("PORT")
	if port == ""{
		port = "8000"
	}

	router := gin.New()
	router.Use(gin.Logger())

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message":"API is healthy"})
	})

	routes.AuthRoutes(router)
	routes.UserRoutes(router)

	log.Println("Server is running....")
	router.Run(":" + port)
}