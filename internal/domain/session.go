package domain

import (
	"context"
	"time"
)

type StudySession struct {
	ID           string    `json:"id"           gorm:"primaryKey;type:uuid"`
	UserID       string    `json:"userId"       gorm:"not null;type:uuid"`
	DeckID       string    `json:"deckId"       gorm:"not null;type:uuid"`
	DeckTitle    string    `json:"deckTitle"    gorm:"not null"`
	Mode         string    `json:"mode"         gorm:"not null"`
	CorrectCount int       `json:"correctCount" gorm:"not null;default:0"`
	WrongCount   int       `json:"wrongCount"   gorm:"not null;default:0"`
	SkippedCount int       `json:"skippedCount" gorm:"not null;default:0"`
	Duration     int       `json:"duration"     gorm:"not null;default:0"`
	XPEarned     int       `json:"xpEarned"     gorm:"not null;default:0"`
	CompletedAt  time.Time `json:"completedAt"  gorm:"not null;default:now()"`
}

type SessionRepository interface {
	Create(ctx context.Context, session *StudySession) error
	GetByUserID(ctx context.Context, userID string, limit int) ([]StudySession, error)
}
