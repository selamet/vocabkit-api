package domain

import (
	"context"
	"time"
)

type StudySession struct {
	ID           string    `json:"id"`
	UserID       string    `json:"userId"`
	DeckID       string    `json:"deckId"`
	DeckTitle    string    `json:"deckTitle"`
	Mode         string    `json:"mode"`
	CorrectCount int       `json:"correctCount"`
	WrongCount   int       `json:"wrongCount"`
	SkippedCount int       `json:"skippedCount"`
	Duration     int       `json:"duration"`
	XPEarned     int       `json:"xpEarned"`
	CompletedAt  time.Time `json:"completedAt"`
}

type SessionRepository interface {
	Create(ctx context.Context, session *StudySession) error
	GetByUserID(ctx context.Context, userID string, limit int) ([]StudySession, error)
}
