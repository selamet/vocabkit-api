package domain

import (
	"context"
	"time"
)

type DeckProgress struct {
	Learned    int `json:"learned"`
	Total      int `json:"total"`
	Percentage int `json:"percentage"`
}

type Deck struct {
	ID             string       `json:"id"`
	AuthorID       string       `json:"authorId"`
	Title          string       `json:"title"`
	Description    string       `json:"description"`
	Emoji          string       `json:"emoji"`
	CoverColor     string       `json:"coverColor"`
	Visibility     string       `json:"visibility"`
	CategoryID     *string      `json:"categoryId"`
	Language       string       `json:"language"`
	TargetLanguage string       `json:"targetLanguage"`
	Tags           []string     `json:"tags"`
	CardCount      int          `json:"cardCount"`
	StudyCount     int          `json:"studyCount"`
	Rating         float64      `json:"rating"`
	RatingCount    int          `json:"ratingCount"`
	Progress       DeckProgress `json:"progress"`
	CreatedAt      time.Time    `json:"createdAt"`
	UpdatedAt      time.Time    `json:"updatedAt"`
}

type DeckFilters struct {
	Query      string
	CategoryID string
	Language   string
	SortBy     string // "popular" | "newest" | "rating"
	AuthorID   string
}

type DeckRepository interface {
	GetAll(ctx context.Context, filters DeckFilters) ([]Deck, error)
	GetByID(ctx context.Context, id string) (*Deck, error)
	GetByAuthorID(ctx context.Context, authorID string) ([]Deck, error)
	Create(ctx context.Context, deck *Deck) error
	Update(ctx context.Context, deck *Deck) error
	Delete(ctx context.Context, id string) error
	IsFavorited(ctx context.Context, userID, deckID string) (bool, error)
	ToggleFavorite(ctx context.Context, userID, deckID string) (bool, error)
}
