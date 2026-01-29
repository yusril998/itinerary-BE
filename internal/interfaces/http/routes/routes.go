package routes

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/usecases"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/database"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/handlers"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/middleware"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/routes/agent"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/validators"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
)

func SetupRoutes(app *fiber.App, database *database.Database, cfg *config.Config, redisClient *redis.Client) {
	validate := validators.InitValidator()
	app.Use(middleware.LocaleMiddleware(validate))

	api := app.Group("/api")

	AIRepo := repositories.NewAIRepository(database.DB)
	aiUsecase := usecases.NewAIUseCase(AIRepo, *cfg, *redisClient)
	aiHandler := handlers.NewAIHandler(aiUsecase, validate)
	agent.SetupAIAgentRoutes(api, aiHandler)

	// Agent V2
	agent.RegisterTripRoutesV2(app, database, cfg, redisClient)

	//Other Setup routes here
}
