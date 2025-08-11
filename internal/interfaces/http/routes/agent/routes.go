package agent

import (
	"github.com/gofiber/fiber/v2"
	"itinerary_ai/internal/interfaces/http/handlers"
	"itinerary_ai/internal/interfaces/http/middleware"
)

func SetupAIAgentRoutes(api fiber.Router, handler *handlers.AIHandler) {
	//api = api.Group("/agent", middleware.JWTMiddleware(cfg))
	api = api.Group("/agent")
	api.Get("/status", handler.CheckAgentStatus)

	api.Use(middleware.JWTMiddleware(handler.AIUsecase.Config))
	api.Post("/prompt", handler.CreateAgentPrompt)
	api.Post("/test-store-redis", handler.TestStoreRedis)
}
