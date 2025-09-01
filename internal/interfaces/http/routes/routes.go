package routes

import (
	"itinerary_ai/internal/application/usecases"
	"itinerary_ai/internal/infrastructure/database"
	"itinerary_ai/internal/infrastructure/repositories"
	"itinerary_ai/internal/interfaces/http/handlers"
	"itinerary_ai/internal/interfaces/http/middleware"
	"itinerary_ai/internal/interfaces/http/routes/agent"
	"itinerary_ai/internal/interfaces/http/validators"
	"itinerary_ai/pkg/config"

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

	//Other Setup routes here
}
