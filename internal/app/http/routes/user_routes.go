package routes

import (
	"myapp/internal/app/http/handlers"

	"github.com/gin-gonic/gin"
)

func UserRoutes(router *gin.RouterGroup) {
	user := router.Group("/users")
	{
		user.GET("/get", handlers.GetUsers)
		user.POST("/create", handlers.CreateUser)
	}
}
