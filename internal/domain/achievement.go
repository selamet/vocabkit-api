package domain

import "time"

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

type UserAchievement struct {
	UserID        string    `gorm:"primaryKey;type:uuid"`
	AchievementID string    `gorm:"primaryKey;type:uuid"`
	UnlockedAt    time.Time `gorm:"not null;default:now()"`
}
