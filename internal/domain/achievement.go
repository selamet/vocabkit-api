package domain

import (
	"context"
	"time"
)

type Achievement struct {
	ID             string     `json:"id"             gorm:"primaryKey;type:uuid"`
	Title          string     `json:"title"          gorm:"not null"`
	Description    string     `json:"description"    gorm:"not null"`
	Icon           string     `json:"icon"           gorm:"not null"`
	Tier           string     `json:"tier"           gorm:"not null"`
	XPReward       int        `json:"xpReward"       gorm:"not null;default:0"`
	ConditionType  string     `json:"conditionType"  gorm:"not null"`
	ConditionValue int        `json:"conditionValue" gorm:"not null"`
	UnlockedAt     *time.Time `json:"unlockedAt"     gorm:"-"`
}

type AchievementRepository interface {
	GetAll(ctx context.Context) ([]Achievement, error)
	GetByUserID(ctx context.Context, userID string) ([]Achievement, error)
	Unlock(ctx context.Context, userID, achievementID string) error
}
