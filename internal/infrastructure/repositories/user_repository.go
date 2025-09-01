package repositories

import (
	"context"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/repositories"
	"gorm.io/gorm"
)

type userRepository struct {
	db *gorm.DB
}

func newUserRepository(db *gorm.DB) repositories.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetById(ctx context.Context, id string) (*entities.User, error) {
	var User entities.User
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&User).Error; err != nil {
		return nil, err
	}

	return &User, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	var User entities.User
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&User).Error; err != nil {
		return nil, err
	}

	return &User, nil
}

func (r *userRepository) GetByFirebaseUID(ctx context.Context, firebaseUID string) (*entities.User, error) {
	var User entities.User
	if err := r.db.WithContext(ctx).Where("firebase_uid = ?", firebaseUID).First(&User).Error; err != nil {
		return nil, err
	}

	return &User, nil
}

func (r *userRepository) Create(ctx context.Context, user *entities.User) (*entities.User, error) {
	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return nil, err
	}

	return user, nil
}
