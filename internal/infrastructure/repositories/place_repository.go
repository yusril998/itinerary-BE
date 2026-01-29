package repositories

import (
	"context"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	domainRepo "github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type placeRepository struct {
	db *gorm.DB
}

func NewPlaceRepository(db *gorm.DB) domainRepo.PlaceRepository {
	return &placeRepository{db: db}
}

func (r *placeRepository) GetByPlaceKey(ctx context.Context, placeKey string) (*entities.Place, error) {
	var place entities.Place
	if err := r.db.WithContext(ctx).Where("place_key = ?", placeKey).First(&place).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &place, nil
}

func (r *placeRepository) UpsertPlace(ctx context.Context, place *entities.Place) error {
	// Gunakan Clause OnConflict untuk update jika place_key sudah ada
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "place_key"}},
		UpdateAll: true,
	}).Create(place).Error
}

func (r *placeRepository) GetPhotosByPlaceID(ctx context.Context, placeID string) ([]entities.PlacePhoto, error) {
	var photos []entities.PlacePhoto
	if err := r.db.WithContext(ctx).Where("place_id = ?", placeID).Order("photo_index ASC").Find(&photos).Error; err != nil {
		return nil, err
	}
	return photos, nil
}

func (r *placeRepository) ReplacePhotos(ctx context.Context, placeID string, photos []entities.PlacePhoto) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("place_id = ?", placeID).Delete(&entities.PlacePhoto{}).Error; err != nil {
			return err
		}
		if len(photos) == 0 {
			return nil
		}
		if err := tx.Create(&photos).Error; err != nil {
			return err
		}
		return nil
	})
}
