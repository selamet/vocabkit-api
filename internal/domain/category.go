package domain

import "context"

type Category struct {
	ID        string `json:"id"        gorm:"primaryKey;type:uuid"`
	Name      string `json:"name"      gorm:"not null"`
	Icon      string `json:"icon"      gorm:"not null"`
	DeckCount int    `json:"deckCount" gorm:"not null;default:0"`
}

type CategoryRepository interface {
	GetAll(ctx context.Context) ([]Category, error)
}
