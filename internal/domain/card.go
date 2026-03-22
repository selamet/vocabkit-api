package domain

import (
	"context"
	"time"
)

type Card struct {
	ID           string    `json:"id"`
	DeckID       string    `json:"deckId"`
	Front        string    `json:"front"`
	Back         string    `json:"back"`
	Hint         string    `json:"hint"`
	Position     int       `json:"position"`
	MasteryLevel int       `json:"masteryLevel"`
	NextReviewAt time.Time `json:"nextReviewAt"`
	EaseFactor   float64   `json:"easeFactor"`
	IntervalDays int       `json:"intervalDays"`
	ReviewCount  int       `json:"reviewCount"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

type CardRepository interface {
	GetByDeckID(ctx context.Context, deckID string) ([]Card, error)
	GetByID(ctx context.Context, id string) (*Card, error)
	Create(ctx context.Context, card *Card) error
	Update(ctx context.Context, card *Card) error
	Delete(ctx context.Context, id string) error
	BulkUpsert(ctx context.Context, deckID string, cards []Card) error
}
