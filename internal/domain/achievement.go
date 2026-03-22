package domain

import (
	"context"
	"time"
)

type Achievement struct {
	ID             string     `json:"id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Icon           string     `json:"icon"`
	Tier           string     `json:"tier"`
	XPReward       int        `json:"xpReward"`
	ConditionType  string     `json:"conditionType"`
	ConditionValue int        `json:"conditionValue"`
	UnlockedAt     *time.Time `json:"unlockedAt"`
}

type AchievementRepository interface {
	GetAll(ctx context.Context) ([]Achievement, error)
	GetByUserID(ctx context.Context, userID string) ([]Achievement, error)
	Unlock(ctx context.Context, userID, achievementID string) error
}
