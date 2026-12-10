package routes

import (
	"DockerGo/middlewares"

	"github.com/gin-gonic/gin"
)

func Setup() *gin.Engine {
	r := gin.New()

	r.Use(middlewares.Logger())

	router := r.Group("/api")

	// register routes
	dockerRoutes(router)

	return r
}
