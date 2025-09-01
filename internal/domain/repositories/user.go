package repositories

import (
	"context"

	"github.com/IT-RIN-AYOSATU/BE-ITINERARY-AI/internal/domain/entities"
)

type UserRepository interface {
	GetById(ctx context.Context, id string) (*entities.User, error)
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
	GetByFirebaseUID(ctx context.Context, firebaseUID string) (*entities.User, error)
	Create(ctx context.Context, user *entities.User) (*entities.User, error)
}
