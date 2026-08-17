package main

import (
	"log"

	"github.com/gofiber/fiber/v2"

	"coding-challenge/api-go/internal/handler"
)

func main() {
	app := fiber.New()

	app.Post("/matrix", handler.ProcessMatrix)

	log.Println("Servidor iniciado en http://localhost:3000")

	if err := app.Listen(":3000"); err != nil {
		log.Fatal(err)
	}
}