package main

import (
	"DockerGo/routes"

	"github.com/pterm/pterm"
)

func main() {
	pterm.DefaultBasicText.Println(pterm.Green("Rodando em http://localhost:8080"))

	router := routes.Setup()
	router.Run(":8080")
}
