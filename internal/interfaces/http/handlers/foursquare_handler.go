package handlers

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/usecases"
	"github.com/gofiber/fiber/v2"
)

func StartingPoint(c *fiber.Ctx) error {
	var req dto.FoursquarePlaceRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	// data, err := usecase.GetFoodDrink(city, limit, radius)
	results, err := usecases.GetFoodDrink(req.Departure, 10, 5000, req.Lat, req.Lon)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(results)
}
