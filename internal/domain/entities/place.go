package entities

import "time"

type Place struct {
	ID              uint      `gorm:"primaryKey"`
	PlaceKey        string    `gorm:"uniqueIndex;size:255"`
	PlaceID         string    `gorm:"size:255;index"`
	Name            string    `gorm:"size:255"`
	City            string    `gorm:"size:255"`
	Address         string    `gorm:"size:512"`
	Latitude        float64
	Longitude       float64
	Rating          float64
	UserRatingsTotal int
	TopReview       string    `gorm:"type:text"`
	Source          string    `gorm:"size:50"`
	LastVerifiedAt  time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (Place) TableName() string {
	return "tt_places"
}

type PlacePhoto struct {
	ID                   uint      `gorm:"primaryKey"`
	PlaceID              string    `gorm:"size:255;index"`
	PhotoIndex           int
	GooglePhotoReference string    `gorm:"size:512"`
	StorageProvider      string    `gorm:"size:50"`
	StoragePath          string    `gorm:"size:512"`
	PublicURL            string    `gorm:"size:1024"`
	Width                int
	Height               int
	Source               string    `gorm:"size:50"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (PlacePhoto) TableName() string {
	return "place_photos"
}

type PlaceReview struct {
	ID                      uint      `gorm:"primaryKey"`
	PlaceID                 string    `gorm:"size:255;index"`
	AuthorName              string    `gorm:"size:255"`
	AuthorURL               string    `gorm:"size:512"`
	Language                string    `gorm:"size:50"`
	OriginalLanguage        string    `gorm:"size:50"`
	ProfilePhotoURL         string    `gorm:"size:1024"`
	Rating                  int
	RelativeTimeDescription string    `gorm:"size:100"`
	Text                    string   `gorm:"type:text"`
	Time                    int64
	Translated              bool
	CreatedAt               time.Time
}

func (PlaceReview) TableName() string {
	return "tt_places_reviews"
}

