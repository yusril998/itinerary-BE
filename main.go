package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/handler/response"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/database"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/redis"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/routes"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/limiter"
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

	database.RunMigrations(db.DB)

	// app := fiber.New(fiber.Config{ErrorHandler: fiberAppErrorHandler})

	app := fiber.New(fiber.Config{
		ErrorHandler: fiberAppErrorHandler,

		// Tambahkan timeout besar agar request berat (AI itinerary) tidak di-cut di 30 detik
		ReadTimeout:  5 * time.Minute,
		WriteTimeout: 5 * time.Minute,
		IdleTimeout:  5 * time.Minute,
	})

	//Middlewares
	app.Use(logger.New())
	app.Use(recover.New())
	app.Use(helmet.New()) // Security Headers: XSS protection, No-Sniff, etc.

	// Rate Limiting (Anti-DDoS / Brute Force Protection)
	// Limit: 100 requests per minute per IP
	app.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP() // Limit by IP
		},
		LimitReached: func(c *fiber.Ctx) error {
			return response.Error(c, fiber.StatusTooManyRequests, "Too many requests, please try again later.", nil)
		},
	}))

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

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on %s:%s", cfg.Server.Host, cfg.Server.Port)
		if err := app.Listen(cfg.Server.Host + ":" + cfg.Server.Port); err != nil {
			log.Fatal("Failed to start server:", err)
		}
	}()

	// Graceful Shutdown Logic
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)

	// Block until signal received
	<-c
	log.Println("Gracefully shutting down...")

	// Create shutdown context with 30s timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// Close DB/Redis connections
	if sqlDB, err := db.DB.DB(); err == nil {
		sqlDB.Close()
	}
	redisClient.Close()

	log.Println("Server exited")
}

func fiberAppErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	var e *fiber.Error
	if errors.As(err, &e) {
		code = e.Code
	}

	return response.Error(c, code, "Internal Server Error", []string{err.Error()})
}
