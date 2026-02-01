package handlers

import (
	"os"

	"github.com/gofiber/fiber/v2"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/application/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/application/usecases"
	infraRepo "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI-TA/internal/infrastructure/repositories"
)

type TripHandlerV2 struct {
	placeService *usecases.PlaceService
}

func NewTripHandlerV2() *TripHandlerV2 {
	placeService := usecases.NewPlaceService()

	return &TripHandlerV2{
		placeService: placeService,
	}
}

func (h *TripHandlerV2) GenerateTripHandlerV2(c *fiber.Ctx) error {
	var req dto.ItineraryDetailV2
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	repo := infraRepo.NewTripRepositoryImplV2(getOpenRouterAPIKey())
	uc := usecases.NewTripUsecaseItineraryV2(repo, h.placeService)

	budgetResp, err := uc.BudgetChecker(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if budgetResp.Code != "200" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"code":     budgetResp.Code,
			"messages": budgetResp.Messages,
			"data":     nil,
		})
	}

	plan, err := uc.GenerateItineraryOnly(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"code":    200,
		"message": "sukses",
		"data":    plan.Itinerary,
	})
}

func getOpenRouterAPIKey() string {
	if v := getenv("OPENROUTER_API_KEY", ""); v != "" {
		return v
	}
	return ""
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func (h *TripHandlerV2) GenerateRecommendationHandlerV2(c *fiber.Ctx) error {
	var req dto.RecommendationRequestV2
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	repo := infraRepo.NewTripRepositoryImplV2(os.Getenv("OPENROUTER_API_KEY"))
	usecase := usecases.NewRecommendationUsecaseV2(repo, h.placeService)

	results, err := usecase.GenerateRecommendationsV2(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(results)
}

func (h *TripHandlerV2) GenerateDetailHandler(c *fiber.Ctx) error {
	var req dto.DetailRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	if req.Name == "" || req.Location == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "field 'name' dan 'location' wajib diisi",
		})
	}

	repo := infraRepo.NewTripRepositoryImplV2(os.Getenv("OPENROUTER_API_KEY"))
	usecase := usecases.NewDetailUsecase(repo, h.placeService)

	result, err := usecase.GenerateDetail(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(result)
}
