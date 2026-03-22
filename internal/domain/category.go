package domain

import "context"

type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Icon      string `json:"icon"`
	DeckCount int    `json:"deckCount"`
}

type CategoryRepository interface {
	GetAll(ctx context.Context) ([]Category, error)
}
