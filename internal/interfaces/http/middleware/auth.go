package middleware

import (
	"strings"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/handler/response"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"

	"github.com/gofiber/fiber/v2"
)

func JWTMiddleware(cfg *config.Config) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")

		if authHeader == "" {
			return response.Error(c, fiber.StatusUnauthorized, "Unauthorized", []string{"Unauthorized access, please provide a valid token"})
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		if tokenString == authHeader {
			return response.Error(c, fiber.StatusUnauthorized, "Unauthorized", []string{"Unauthorized access, please provide a valid token"})
		}

		claims, err := utils.ValidateJWT(tokenString, cfg.JWT.Secret)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "Unauthorized", []string{"Unauthorized access, token is invalid or expired"})
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("email", claims.Email)

		return c.Next()
	}
}

func CORSMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Access-Control-Allow-Origin", "*")
		c.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")

		if c.Method() == "OPTIONS" {
			return c.SendStatus(fiber.StatusOK)
		}

		return c.Next()
	}
}
