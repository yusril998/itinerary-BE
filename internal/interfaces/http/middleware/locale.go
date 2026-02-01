package middleware

import (
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/interfaces/http/validators"
	"github.com/gofiber/fiber/v2"
)

// Inject translator into context
func LocaleMiddleware(v validators.ValidatorInterface) fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Ambil lang dari query param atau header
		lang := c.Query("lang")
		if lang == "" {
			lang = c.Get("Accept-Language", "en")
		}

		// Ambil translator
		trans := v.GetTranslator(lang)

		// Simpan ke context
		c.Locals("translator", trans)

		return c.Next()
	}
}
