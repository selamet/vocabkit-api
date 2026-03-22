package domain

import (
	"context"
	"time"

	"github.com/lib/pq"
)

type DeckProgress struct {
	Learned    int `json:"learned"`
	Total      int `json:"total"`
	Percentage int `json:"percentage"`
}

type Deck struct {
	ID             string         `json:"id"             gorm:"primaryKey;type:uuid"`
	AuthorID       string         `json:"authorId"       gorm:"not null;type:uuid"`
	Title          string         `json:"title"          gorm:"not null"`
	Description    string         `json:"description"    gorm:"not null;default:''"`
	Emoji          string         `json:"emoji"          gorm:"not null;default:'📚'"`
	CoverColor     string         `json:"coverColor"     gorm:"not null;default:'#4f46e5'"`
	Visibility     string         `json:"visibility"     gorm:"not null;default:'private'"`
	CategoryID     *string        `json:"categoryId"     gorm:"type:uuid"`
	Language       string         `json:"language"       gorm:"not null;default:''"`
	TargetLanguage string         `json:"targetLanguage" gorm:"not null;default:''"`
	Tags           pq.StringArray `json:"tags"           gorm:"type:text[];not null;default:'{}'"`
	CardCount      int            `json:"cardCount"      gorm:"not null;default:0"`
	StudyCount     int            `json:"studyCount"     gorm:"not null;default:0"`
	Rating         float64        `json:"rating"         gorm:"type:numeric(3,2);not null;default:0"`
	RatingCount    int            `json:"ratingCount"    gorm:"not null;default:0"`
	Progress       DeckProgress   `json:"progress"       gorm:"-"`
	CreatedAt      time.Time      `json:"createdAt"      gorm:"not null;default:now()"`
	UpdatedAt      time.Time      `json:"updatedAt"      gorm:"not null;default:now()"`
}

type DeckFilters struct {
	Query      string
	CategoryID string
	Language   string
	SortBy     string // "popular" | "newest" | "rating"
	AuthorID   string
	ViewerID   string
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
