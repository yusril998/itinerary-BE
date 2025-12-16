package main

import (
	"errors"
	"log"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/handler/response"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/database"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/redis"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/routes"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()
	db, err := database.NewDatabase(cfg)

	redisClient := redis.InitClient(cfg.Redis)

	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	app := fiber.New(fiber.Config{ErrorHandler: fiberAppErrorHandler})

	// app := fiber.New(fiber.Config{
	// 	ErrorHandler: fiberAppErrorHandler,

	// 	// Tambahkan timeout besar agar request berat (AI itinerary) tidak di-cut di 30 detik
	// 	ReadTimeout:  5 * time.Minute,
	// 	WriteTimeout: 5 * time.Minute,
	// 	IdleTimeout:  5 * time.Minute,
	// })

	//Middlewares
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     "*",
		AllowMethods:     "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowCredentials: false,
	}))

	app.Get("/health", func(c *fiber.Ctx) error {
		return response.Success(c, fiber.StatusOK, map[string]string{
			"status": "ok",
		}, "Health check passed")
	})

	routes.SetupRoutes(app, db, cfg, redisClient)

	if err := app.Listen(cfg.Server.Host + ":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}

	log.Printf("Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
}

func fiberAppErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var e *fiber.Error
	if errors.As(err, &e) {
		code = e.Code
	}

	return response.Error(c, code, "Internal Server Error", []string{err.Error()})
}
