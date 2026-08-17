package handler

import (
	"github.com/gofiber/fiber/v2"

	"coding-challenge/api-go/internal/model"
	"coding-challenge/api-go/internal/service"
)

func ProcessMatrix(c *fiber.Ctx) error {
	var request model.MatrixRequest

	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "JSON inválido",
		})
	}

	Q, R, err := service.QRDecomposition(request.Matrix)

	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	statistics, err := service.SendToNode(Q, R)

	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	response := struct {
		Q          [][]float64 `json:"q"`
		R          [][]float64 `json:"r"`
		Statistics interface{} `json:"statistics"`
	}{
		Q:          Q,
		R:          R,
		Statistics: statistics,
	}

	return c.JSON(response)
}