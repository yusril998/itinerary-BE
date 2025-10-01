package usecases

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

	"github.com/redis/go-redis/v9"
	"resty.dev/v3"
)

type AIUsecase struct {
	AIRepository *repositories.AIRepository
	Config       *config.Config
	RedisClient  *redis.Client
}

func NewAIUseCase(aiRepo repositories.AIRepository, cfg config.Config, client redis.Client) AIUsecase {
	return AIUsecase{
		AIRepository: &aiRepo,
		Config:       &cfg,
		RedisClient:  &client,
	}
}

func (a *AIUsecase) GetRedis(ctx context.Context, key string) (string, error) {
	result, err := a.RedisClient.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}

	return result, err
}

func (a *AIUsecase) GetAgentStatus() config.OpenRouterConfig {
	return a.Config.OpenRouter
}

func (a *AIUsecase) TestStoreRedis(dto sharedDTO.ItineraryPrompt) {
	ctx := context.Background()
	var result sharedDTO.OpenRouterResponse

	value, err := utils.StructToString(dto)
	if err != nil {
		utils.Log.Error("Failed to generate cache key", "error", err)
		return
	}

	existing, err := a.GetRedis(ctx, value)
	if err == nil && existing != "" {
		utils.Log.Info("Cache hit", "key", value)
		if err := json.Unmarshal([]byte(existing), &result); err == nil {
			utils.Log.Info("Cached response found", "key", value, "response", result)
			return
		}
		utils.Log.Info("Failed to unmarshal cached response", "error", err)
	} else {
		utils.Log.Info("Cache miss", "key", value)
	}

	value2, err := utils.StructToString(sharedDTO.GenerateOpenRouterResponseExample())

	ttl := time.Duration(1) * time.Minute
	utils.Log.Info("Caching response", "key", value, "ttl", ttl)
	if err := a.RedisClient.Set(ctx, value, value2, time.Duration(2)*time.Minute).Err(); err != nil {
		utils.Log.Info("Failed to cache response", "error", err)
	}

	//Unmarshal to struct
	existing, err = a.GetRedis(ctx, value)
	if err == nil && existing != "" {
		utils.Log.Info("The stored", "key", existing)
	} else {
		utils.Log.Info("Cache miss 2", "key", dto)
	}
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
		fmt.Println("Data promt:", itineraryResponse)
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
	fmt.Println("flightPick:", flightPick)
	if err != nil {
		utils.Log.Info("Amadeus search failed", "err", err)
	 	return nil, nil, fmt.Errorf("failed to connect Amadeus: %w", err)
	} else {
		// Jika lebih 1 hari
		if len(itineraryResponse.Days) > 0 {
			// flight berangkat
			    airlineName := flightPick.AirlineName
				if airlineName == "" {
					airlineName = "Flight"
				}

				airlineCode := flightPick.AirlineCode
				if airlineCode == "" {
					airlineCode = "-"
				}
			departFlight := sharedDTO.Activity{
				Category:    "Transportation-Flight",
				Label:       fmt.Sprintf("Flight %s → %s", origin, dest),
				Title:       fmt.Sprintf("%s (%s)", airlineName, airlineCode),
				Time:        "morning",
				Duration:    "varies",
				Price:       int(flightPick.Total),
				AirlineName: flightPick.AirlineName,
				AirlineCode: flightPick.AirlineCode,
				Currency:    flightPick.Currency,
				Description: fmt.Sprintf("Flight with %s from %s to %s", flightPick.AirlineName, origin, dest),
			}

			itineraryResponse.Days[0].Activities = append([]sharedDTO.Activity{departFlight}, itineraryResponse.Days[0].Activities...)
		}

		// lebih dari 1 hari
		if len(itineraryResponse.Days) > 1 {
			lastIdx := len(itineraryResponse.Days) - 1

			//  flight pulang
			    airlineName := flightPick.AirlineName
				if airlineName == "" {
					airlineName = "Flight"
				}

				airlineCode := flightPick.AirlineCode
				if airlineCode == "" {
					airlineCode = "-"
				}
			returnFlight := sharedDTO.Activity{
				Category:    "Transportation-Flight",
				Label:       fmt.Sprintf("Flight %s → %s", dest, origin),
				Title:       fmt.Sprintf("%s (%s)", airlineName, airlineCode),
				Time:        "evening",
				Duration:    "varies",
				Price:       int(flightPick.Total), 
				AirlineName: flightPick.AirlineName,
				AirlineCode: flightPick.AirlineCode,
				Currency:    flightPick.Currency,
				Description: fmt.Sprintf("Return flight with %s from %s to %s", flightPick.AirlineName, dest, origin),
			}

			// Tambahkan di akhir hari terakhir
			itineraryResponse.Days[lastIdx].Activities = append(itineraryResponse.Days[lastIdx].Activities, returnFlight)
		}

		itineraryResponse.Total = utils.RecalculateTotal(itineraryResponse)

	}

	finalJSONBytes, _ := json.Marshal(itineraryResponse)
	if len(finalJSONBytes) > 0 {
		if _, err = a.RedisClient.Set(ctx, keyPromptValue, string(finalJSONBytes), ttl).Result(); err != nil {
			utils.Log.Info("Failed to cache response", "error", err)
		}
	}
	tokenUsageStr, _ = utils.StructToString(openRouterResponse.Usage)
	if _, err = a.RedisClient.Set(ctx, tokenUsageKey, tokenUsageStr, ttl).Result(); err != nil {
		utils.Log.Error("Failed to cache token usage", "error", err)
	}


	return &sharedDTO.ItineraryFormattedResponse{
		Result: itineraryResponse,
		Usage:  openRouterResponse.Usage,
	}, nil, nil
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
				Content: utils.ReadFile("internal/resources/prompts/system_prompt.txt"),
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
