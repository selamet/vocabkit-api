package domain

import (
	"time"

	"github.com/lib/pq"
)

type DeckProgress struct {
	Learned    int `json:"learned"`
	Reviewing  int `json:"reviewing"`
	NotStarted int `json:"notStarted"`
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

type DeckFavorite struct {
	UserID    string    `gorm:"primaryKey;type:uuid"`
	DeckID    string    `gorm:"primaryKey;type:uuid"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
}

type DeckFilters struct {
	Query      string
	CategoryID string
	Language   string
	SortBy     string // "popular" | "newest" | "rating"
	Page       int    // 1-based, default 1
	PageSize   int    // default 20, max 100
}
