package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/gofiber/fiber/middleware"
)

func UserRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.Use(middleware.Authentication())
	incomingRoutes.GET("/users", controllers.GetAllUsers())
	incomingRoutes.GET("/users/:user_id", controllers.GetAUser())
}