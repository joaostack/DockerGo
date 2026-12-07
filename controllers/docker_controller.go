package controllers

import (
	"DockerGo/docker"
	"strings"

	"github.com/gin-gonic/gin"
)

// Classe Controllers que contém os métodos de controle para lidar com as rotas relacionadas aos usuários e containers Docker
// Ela possui um campo dockerClient que é uma instância de DockerClient, permitindo a interação com o Docker. (injeção de dependência)
type Controllers struct {
	dockerClient *docker.DockerClient
}

// Método construtor para criar uma nova instância de Controllers
// Ele recebe um DockerClient como parâmetro e retorna um ponteiro para Controllers
func NewControllers(dockerClient *docker.DockerClient) *Controllers {
	return &Controllers{
		dockerClient: dockerClient,
	}
}

func (ctrl *Controllers) Health(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Health check passed",
	})
}

func (ctrl *Controllers) GetContainers(c *gin.Context) {
	containerNames, err := ctrl.dockerClient.GetContainers()
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	if len(containerNames) == 0 {
		c.JSON(200, gin.H{
			"message": "No containers found",
		})
		return
	}

	c.JSON(200, gin.H{
		"containers": containerNames,
	})
}

func (ctrl *Controllers) PullImage(c *gin.Context) {
	imageName := c.Query("image")
	if strings.TrimSpace(imageName) == "" {
		c.JSON(400, gin.H{
			"error": "Image name is required",
		})
		return
	}

	response, err := ctrl.dockerClient.PullImage(imageName)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	defer response.Close()

	c.JSON(200, gin.H{
		"message": "Image pulled successfully",
	})
}

func (ctrl *Controllers) RemoveImage(c *gin.Context) {
	imageName := c.Query("image")
	if strings.TrimSpace(imageName) == "" {
		c.JSON(400, gin.H{
			"error": "Image name is required",
		})
		return
	}

	result, err := ctrl.dockerClient.RemoveImage(imageName)
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{
		"message": "Image removed successfully",
		"result":  result,
	})
}

func (ctrl *Controllers) GetImages(c *gin.Context) {
	imageNames, err := ctrl.dockerClient.GetImages()
	if err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	if len(imageNames) == 0 {
		c.JSON(200, gin.H{
			"message": "No images found",
		})
		return
	}

	c.JSON(200, gin.H{
		"images": imageNames,
	})
}
