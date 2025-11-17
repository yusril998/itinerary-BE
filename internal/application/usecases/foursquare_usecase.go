package usecases

import "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/infrastructure/repositories"

func GetFoodDrink(city string, limit, radius int, lat string, lon string) ([]map[string]interface{}, error) {
	repo := repositories.NewFoursquareRepository()
	return repo.SearchFoodDrink(city, limit, radius, lat, lon)
}
