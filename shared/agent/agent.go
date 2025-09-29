package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/repositories"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/pkg/utils"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/shared/third_party/amadeus"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/config"
	sharedDTO "github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/dto"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared/resources"
	"github.com/redis/go-redis/v9"
	"resty.dev/v3"
)

type AIUsecase struct {
	AIRepository *repositories.AIRepository
	Config       *config.Config
	RedisClient  *redis.Client
}
func (a *AIUsecase) GetRedis(ctx context.Context, key string) (string, error) {
	result, err := a.RedisClient.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}

	return result, err
}
func (a *AIUsecase) getCachedItinerary(ctx context.Context, keyPromptValue, tokenUsageKey string) (*sharedDTO.ItineraryFormattedResponse, error) {
	var itineraryResponse sharedDTO.ItineraryResponse
	var tokenUsage sharedDTO.OpenRouterUsage

	existingResult, err := a.GetRedis(ctx, keyPromptValue)
	if err != nil || existingResult == "" {
		utils.Log.Info("Cache miss", "key", keyPromptValue)
		return nil, err
	}
	utils.Log.Info("Cache hit", "key", keyPromptValue)
	if err := json.Unmarshal([]byte(existingResult), &itineraryResponse); err != nil {
		utils.Log.Error("Failed to unmarshal cached response", "error", err)
		return nil, err
	}

	existingUsage, err := a.GetRedis(ctx, tokenUsageKey)
	if err != nil || existingUsage == "" {
		utils.Log.Info("Token usage cache miss", "key", tokenUsageKey)
		return nil, err
	}
	utils.Log.Info("Token usage cache hit", "key", tokenUsageKey)
	if err := json.Unmarshal([]byte(existingUsage), &tokenUsage); err != nil {
		utils.Log.Error("Failed to unmarshal token usage from cache", "error", err)
		return nil, err
	}

	return &sharedDTO.ItineraryFormattedResponse{
		Result: itineraryResponse,
		Usage:  tokenUsage,
	}, nil
}
func (a *AIUsecase) requestOpenRouter(keyPromptValue string) (sharedDTO.OpenRouterResponse, *sharedDTO.OpenRouterError, error) {
	var openRouterResponse sharedDTO.OpenRouterResponse
	var resultError sharedDTO.OpenRouterError

	client := resty.New()
	defer client.Close()

	client.SetHeaders(map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + a.Config.OpenRouter.APIKey,
	})

	body := sharedDTO.OpenRouterPrompt{
		Model: a.Config.OpenRouter.ModelName,
		Messages: []sharedDTO.OpenRouterMessage{
			{
				Role:    "system",
			Content: resources.SystemPrompt,
			},
			{
				Role:    "user",
				Content: keyPromptValue,
			},
		},
		Temperature: a.Config.OpenRouter.Temperature,
	}

	resp, err := client.R().
		SetBody(body).
		SetResult(&openRouterResponse).
		SetError(&resultError).
		Post(a.Config.OpenRouter.BaseURL + "/v1/chat/completions")

	if err != nil {
		return openRouterResponse, nil, err
	}
	if resp.IsError() {
		return openRouterResponse, &resultError, nil
	}
	return openRouterResponse, nil, nil
}
func (a *AIUsecase) GenerateItineraryPrompt(dto sharedDTO.ItineraryPrompt) (*sharedDTO.ItineraryFormattedResponse, *sharedDTO.OpenRouterError, error) {
	ctx := context.Background()

	dto.ToLower()
	keyPromptValue, err := utils.StructToString(dto)
	if err != nil {
		utils.Log.Error("Failed to generate cache key", "error", err)
		return nil, nil, err
	}
	tokenUsageKey := fmt.Sprintf("token_usage:%s", keyPromptValue)

	// Try to get cached itinerary response
	if formatted, err := a.getCachedItinerary(ctx, keyPromptValue, tokenUsageKey); err == nil && formatted != nil {
		return formatted, nil, nil
	}

	utils.Log.Info("Making request to OpenRouter", "model", a.Config.OpenRouter.ModelName)
	openRouterResponse, resultError, err := a.requestOpenRouter(keyPromptValue)
	if err != nil {
		utils.Log.Info("API request failed", "error", err)
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}
	if resultError != nil {
		msg := resultError.Error.Message
		if msg == "" {
			msg = "unknown error from OpenRouter"
		}
		utils.Log.Info("OpenRouter API error", "error", msg)
		return nil, resultError, errors.New(msg)
	}

	// Cache response and token usage to Redis
	ttl := 5 * time.Hour
	cleanJSON, errClean := utils.CleanJSONResponse(openRouterResponse.Choices[0].Message.Content)
	if errClean != nil {
		utils.Log.Info("Failed to clean JSON from OpenRouter", "error", errClean)
	} else {
		utils.Log.Info("Caching cleaned response", "key", keyPromptValue, "ttl", ttl)
		if _, err := a.RedisClient.Set(ctx, keyPromptValue, cleanJSON, ttl).Result(); err != nil {
			utils.Log.Info("Failed to cache response", "error", err)
		}
	}

	tokenUsageStr, err := utils.StructToString(openRouterResponse.Usage)
	if err != nil {
		utils.Log.Error("Failed to convert token usage to string", "error", err)
		return nil, nil, fmt.Errorf("failed to convert token usage to string: %w", err)
	}
	if _, err := a.RedisClient.Set(ctx, tokenUsageKey, tokenUsageStr, ttl).Result(); err != nil {
		utils.Log.Error("Failed to cache token usage", "error", err)
	}

	// Unmarshal the response content into ItineraryResponse
	var itineraryResponse sharedDTO.ItineraryResponse
	if err := json.Unmarshal([]byte(cleanJSON), &itineraryResponse); err != nil {
		utils.Log.Error("Failed to unmarshal OpenRouter response", "error", err, "response", cleanJSON)
		return nil, nil, fmt.Errorf("failed to unmarshal OpenRouter response: %w", err)
	}

	ama := amadeus.Client{
		BaseURL: a.Config.Amadeus.BaseURL, 
		Key:     a.Config.Amadeus.Key,
		Secret:  a.Config.Amadeus.Secret,
	}

	origin := dto.IATAFrom
	dest := dto.IATAReturn
	date := dto.StartDate
	if date == "" {
		date = time.Now().AddDate(0, 0, 7).Format("2006-01-02") 
	}
	currency := dto.Currency
	if currency == "" {
		currency = "USD"
	}
	maxPrice := strconv.Itoa(dto.Budget)
	maxOffers := 5

	flightPick, err := ama.SearchCheapest(origin, dest, date, currency, maxOffers, maxPrice)
	if err != nil {
		utils.Log.Info("Amadeus search failed", "err", err)
	} else {
		// Konversi harga kalau schema AI minta USD
		priceUSD := utils.ConvertToUSD(flightPick.Total, currency)

		// Update journey → Departure
		itineraryResponse.Journey.Departure.City = origin
		itineraryResponse.Journey.Departure.Destination = dest
		itineraryResponse.Journey.Departure.Transport = fmt.Sprintf("Flight • %s (%s)", flightPick.AirlineName, flightPick.AirlineCode)
		itineraryResponse.Journey.Departure.Price = int(flightPick.Total)
		// Update journey → Return (pakai harga sama untuk simplifikasi)
		itineraryResponse.Journey.Return.City = dest
		itineraryResponse.Journey.Return.Destination = origin
		itineraryResponse.Journey.Return.Transport = fmt.Sprintf("Flight • %s (%s)", flightPick.AirlineName, flightPick.AirlineCode)
		itineraryResponse.Journey.Return.Price = int(flightPick.Total)

		// Hitung ulang total
		itineraryResponse.Total = utils.RecalculateTotal(itineraryResponse)
	}

	// 5. Cache hasil final
	finalJSONBytes, _ := json.Marshal(itineraryResponse)
	if len(finalJSONBytes) > 0 {
		if _, err = a.RedisClient.Set(ctx, keyPromptValue, string(finalJSONBytes), ttl).Result(); err != nil {
			utils.Log.Info("Failed to cache response", "error", err)
		}
	}
	tokenUsageStr, _ := utils.StructToString(openRouterResponse.Usage)
	if _, err = a.RedisClient.Set(ctx, tokenUsageKey, tokenUsageStr, ttl).Result(); err != nil {
		utils.Log.Error("Failed to cache token usage", "error", err)
	}


	return &sharedDTO.ItineraryFormattedResponse{
		Result: itineraryResponse,
		Usage:  openRouterResponse.Usage,
	}, nil, nil
}