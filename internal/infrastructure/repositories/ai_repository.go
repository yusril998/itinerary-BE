package repositories

import (
	"gorm.io/gorm"
)

type AIRepository struct {
	Db *gorm.DB
}

func NewAIRepository(db *gorm.DB) AIRepository {
	return AIRepository{
		Db: db,
	}
}
