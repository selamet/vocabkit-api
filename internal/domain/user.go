package domain

import (
	"context"
	"time"
)

type User struct {
	ID            string     `json:"id"            gorm:"primaryKey;type:uuid"`
	Email         string     `json:"email"         gorm:"uniqueIndex;not null"`
	Name          string     `json:"name"          gorm:"not null"`
	PasswordHash  string     `json:"-"             gorm:"not null"`
	Avatar        string     `json:"avatar"        gorm:"not null;default:''"`
	Bio           string     `json:"bio"           gorm:"not null;default:''"`
	Level         string     `json:"level"         gorm:"not null;default:'beginner'"`
	LevelProgress int        `json:"levelProgress" gorm:"not null;default:0"`
	Points        int        `json:"points"        gorm:"not null;default:0"`
	Streak        int        `json:"streak"        gorm:"not null;default:0"`
	CardsLearned  int        `json:"cardsLearned"  gorm:"not null;default:0"`
	DeckCount     int        `json:"deckCount"     gorm:"not null;default:0"`
	LastStudyAt   *time.Time `json:"lastStudyAt"`
	JoinedAt      time.Time  `json:"joinedAt"      gorm:"not null;default:now()"`
	UpdatedAt     time.Time  `json:"updatedAt"     gorm:"not null;default:now()"`
}

type UserRepository interface {
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Create(ctx context.Context, user *User) error
	Update(ctx context.Context, user *User) error
}
