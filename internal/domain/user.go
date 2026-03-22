package domain

import (
	"context"
	"time"
)

type User struct {
	ID           string     `json:"id"`
	Email        string     `json:"email"`
	Name         string     `json:"name"`
	PasswordHash string     `json:"-"`
	Avatar       string     `json:"avatar"`
	Bio          string     `json:"bio"`
	Level        string     `json:"level"`
	LevelProgress int       `json:"levelProgress"`
	Points       int        `json:"points"`
	Streak       int        `json:"streak"`
	CardsLearned int        `json:"cardsLearned"`
	DeckCount    int        `json:"deckCount"`
	LastStudyAt  *time.Time `json:"lastStudyAt"`
	JoinedAt     time.Time  `json:"joinedAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

type UserRepository interface {
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
}
