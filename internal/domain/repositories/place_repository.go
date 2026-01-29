package repositories

import (
	"context"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
)

type PlaceRepository interface {
	GetByPlaceKey(ctx context.Context, placeKey string) (*entities.Place, error)
	UpsertPlace(ctx context.Context, place *entities.Place) error
	GetPhotosByPlaceID(ctx context.Context, placeID string) ([]entities.PlacePhoto, error)
	ReplacePhotos(ctx context.Context, placeID string, photos []entities.PlacePhoto) error
}

