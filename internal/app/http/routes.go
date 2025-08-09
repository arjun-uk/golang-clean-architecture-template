package http

import (
	"fmt"
	"myapp/internal/app/http/routes"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")
	{
		api.GET("/hello", func(ctx *gin.Context) {
			fmt.Print("sdsdsd")
		})
		routes.UserRoutes(api)
	}
}
