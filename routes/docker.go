package routes

import (
	"DockerGo/controllers"
	"DockerGo/docker"

	"github.com/gin-gonic/gin"
)

func dockerRoutes(router *gin.RouterGroup) {
	docker := docker.NewDockerClient()
	controllers := controllers.NewControllers(docker)

	group := router.Group("/docker")
	group.GET("/health", controllers.Health)
	group.GET("/containers", controllers.GetContainers)
	group.GET("/images", controllers.GetImages)
	group.POST("/images/pull", controllers.PullImage)
	group.DELETE("/images", controllers.RemoveImage)
}
