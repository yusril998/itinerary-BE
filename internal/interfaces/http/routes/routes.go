package routes

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/interfaces/http/middleware"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/interfaces/http/routes/agent"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/interfaces/http/validators"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/pkg/config"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, cfg *config.Config) {
	validate := validators.InitValidator()
	app.Use(middleware.LocaleMiddleware(validate))

	// Agent V2 (Trip Generation)
	agent.RegisterTripRoutesV2(app, cfg)
}
