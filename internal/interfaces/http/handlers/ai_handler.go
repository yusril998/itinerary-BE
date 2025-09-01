package handlers

import (
	sharedDTO "github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/dto"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/application/usecases"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/handler/response"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/interfaces/http/validators"

	ut "github.com/go-playground/universal-translator"
	"github.com/gofiber/fiber/v2"
)

type AIHandler struct {
	AIUsecase usecases.AIUsecase
	Validator validators.ValidatorInterface
}

func NewAIHandler(aiUsecase usecases.AIUsecase, validate validators.ValidatorInterface) *AIHandler {
	return &AIHandler{
		AIUsecase: aiUsecase,
		Validator: validate,
	}
}

func (h *AIHandler) CheckAgentStatus(c *fiber.Ctx) error {
	return response.Success(c, fiber.StatusOK, h.AIUsecase.GetAgentStatus(), "Agent is running")
}

func (h *AIHandler) TestStoreRedis(c *fiber.Ctx) error {
	var prompt sharedDTO.ItineraryPrompt
	_ = c.BodyParser(&prompt)

	translator := c.Locals("translator").(ut.Translator)
	errors := h.Validator.ValidateErrorsAsList(prompt, translator)

	if errors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, errors[0], errors)
	}

	h.AIUsecase.TestStoreRedis(prompt)

	return response.Success(c, fiber.StatusOK, nil, "Data stored in Redis successfully")
}

func (h *AIHandler) CreateAgentPrompt(c *fiber.Ctx) error {
	var prompt sharedDTO.ItineraryPrompt
	_ = c.BodyParser(&prompt)

	translator := c.Locals("translator").(ut.Translator)
	errors := h.Validator.ValidateErrorsAsList(prompt, translator)

	if errors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, errors[0], errors)
	}

	result, _, err := h.AIUsecase.GenerateItineraryPrompt(prompt)

	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Failed to create agent prompt", []string{err.Error()})
	}

	return response.Success(c, fiber.StatusCreated, result, "Agent prompt created successfully")
}
