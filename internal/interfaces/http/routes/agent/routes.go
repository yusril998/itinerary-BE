package agent

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/handlers"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/middleware"
	"github.com/gofiber/fiber/v2"
)

func SetupAIAgentRoutes(api fiber.Router, handler *handlers.AIHandler) {
	//api = api.Group("/agent", middleware.JWTMiddleware(cfg))
	api = api.Group("/agent")
	api.Get("/status", handler.CheckAgentStatus)

	api.Use(middleware.JWTMiddleware(handler.AIUsecase.Config))
	api.Post("/prompt", handler.CreateAgentPrompt)
	api.Post("/test-store-redis", handler.TestStoreRedis)
}
