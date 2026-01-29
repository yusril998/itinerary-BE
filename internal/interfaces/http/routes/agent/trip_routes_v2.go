package agent

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/database"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/handlers"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/middleware"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

func RegisterTripRoutesV2(app *fiber.App, db *database.Database, cfg *config.Config, redisClient *redis.Client) {
	h := handlers.NewTripHandlerV2(db.DB, redisClient)

	v2 := app.Group("/v2", middleware.JWTMiddleware(cfg))
	v2.Post("/starting-point", handlers.StartingPoint)
	v2.Post("/generate-trip", h.GenerateTripHandlerV2)
	v2.Post("/recommendation", h.GenerateRecommendationHandlerV2)
	v2.Post("/detail-itinerary", h.GenerateDetailHandler)
}
