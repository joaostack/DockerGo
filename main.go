package main

import (
	"DockerGo/models"
	"DockerGo/routes"

	"github.com/pterm/pterm"
)

func main() {
	pterm.DefaultBasicText.Println(pterm.Green("Rodando em http://localhost:8080"))

	models.OpenDB()
	router := routes.Setup()
	router.Run(":8080")
}
