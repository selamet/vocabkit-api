package domain

import "time"

type Card struct {
	ID           string    `json:"id"           gorm:"primaryKey;type:uuid"`
	DeckID       string    `json:"deckId"       gorm:"not null;type:uuid"`
	Front        string    `json:"front"        gorm:"not null"`
	Back         string    `json:"back"         gorm:"not null"`
	Hint         string    `json:"hint"         gorm:"not null;default:''"`
	Position     int       `json:"position"     gorm:"not null;default:0"`
	MasteryLevel int       `json:"masteryLevel" gorm:"not null;default:0"`
	NextReviewAt time.Time `json:"nextReviewAt" gorm:"not null;default:now()"`
	EaseFactor   float64   `json:"easeFactor"   gorm:"type:numeric(4,2);not null;default:2.50"`
	IntervalDays int       `json:"intervalDays" gorm:"not null;default:0"`
	ReviewCount  int       `json:"reviewCount"  gorm:"not null;default:0"`
	CreatedAt    time.Time `json:"createdAt"    gorm:"not null;default:now()"`
	UpdatedAt    time.Time `json:"updatedAt"    gorm:"not null;default:now()"`
}
