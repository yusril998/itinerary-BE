package usecases

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-SHARED/shared"
	"itinerary_ai/internal/infrastructure/repositories"
	"itinerary_ai/pkg/config"
	"itinerary_ai/pkg/utils"
	"log"
	"time"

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

func (a *AIUsecase) SetRedis(ctx context.Context, key string, value interface{}, duration time.Duration) error {
	if err := a.RedisClient.Set(ctx, key, value, duration).Err(); err != nil {
		return err
	}
	return nil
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

func (a *AIUsecase) TestStoreRedis(dto shared.ItineraryPrompt) {
	ctx := context.Background()
	var result shared.OpenRouterResponse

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

	value2, err := utils.StructToString(shared.GenerateOpenRouterResponseExample())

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

func (a *AIUsecase) MakePrompt(dto shared.ItineraryPrompt) (*shared.OpenRouterResponse, *shared.OpenRouterError, error) {
	var result shared.OpenRouterResponse
	var resultError shared.OpenRouterError

	ctx := context.Background()
	utils.Log.Info("Starting MakePrompt request", "prompt", dto)

	// if already has in the cache
	key, err := utils.StructToString(dto)
	if err != nil {
		utils.Log.Error("Failed to generate cache key", "error", err)
		return nil, nil, err
	}

	existing, err := a.GetRedis(ctx, key)
	if err == nil && existing != "" {
		utils.Log.Info("Cache hit", "key", key)
		if err := json.Unmarshal([]byte(existing), &result); err == nil {
			return &result, nil, nil
		}
		utils.Log.Error("Failed to unmarshal cached response", "error", err)
	} else {
		utils.Log.Info("Cache miss", "key", key)
	}

	log.Println()
	panic(key + " " + existing)

	utils.Log.Info("Making request to OpenRouter", "model", a.Config.OpenRouter.ModelName)
	client := resty.New()
	defer client.Close()

	client.SetHeaders(map[string]string{
		"Content-Type":  "application/json",
		"Authorization": "Bearer " + a.Config.OpenRouter.APIKey,
	})

	value, err := utils.StructToString(dto)
	if err != nil {
		utils.Log.Error("Failed to convert DTO to string", "error", err)
		return nil, nil, fmt.Errorf("failed to convert DTO to string: %w", err)
	}

	body := shared.OpenRouterPrompt{
		Model: a.Config.OpenRouter.ModelName,
		Messages: []shared.OpenRouterMessage{
			{
				Role:    "system",
				Content: utils.ReadFile("internal/resources/prompts/system_prompt.txt"),
			},
			{
				Role:    "user",
				Content: value,
			},
		},
		Temperature: a.Config.OpenRouter.Temperature,
	}

	utils.Log.Debug("Sending API request to OpenRouter")
	resp, err := client.R().
		SetBody(body).
		SetResult(&result).
		SetError(&resultError).
		Post(a.Config.OpenRouter.BaseURL + "/v1/chat/completions")

	if err != nil {
		utils.Log.Error("API request failed", "error", err)
		return nil, nil, fmt.Errorf("request failed: %w", err)
	}

	if resp.IsError() {
		msg := resultError.Error.Message
		if msg == "" {
			msg = "unknown error from OpenRouter"
		}
		utils.Log.Error("OpenRouter API error", "status", resp.StatusCode(), "error", msg)
		return nil, &resultError, errors.New(msg)
	}

	utils.Log.Info("Successfully received response from OpenRouter")

	// Cache Response to Redis
	key, err = utils.StructToString(dto)
	value, err2 := utils.StructToString(result.Choices[0].Message.Content)
	if err == nil && err2 == nil {
		ttl := time.Duration(1) * time.Minute
		utils.Log.Debug("Caching response", "key", key, "ttl", ttl)
		if cacheErr := a.SetRedis(ctx, key, value, ttl); cacheErr != nil {
			utils.Log.Error("Failed to cache response", "error", cacheErr)
		}
	} else {
		utils.Log.Error("Failed to generate cache keys", "keyErr", err, "valueErr", err2)
	}

	return &result, nil, nil
}
