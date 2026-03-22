package postgres

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type achievementRepo struct{ db *gorm.DB }

func (r *achievementRepo) GetAll(ctx context.Context) ([]domain.Achievement, error) {
	var achievements []domain.Achievement
	err := r.db.WithContext(ctx).
		Order("tier, xp_reward").
		Find(&achievements).Error
	return achievements, err
}

func (r *achievementRepo) GetByUserID(ctx context.Context, userID string) ([]domain.Achievement, error) {
	type row struct {
		domain.Achievement
		UnlockedAt *time.Time `gorm:"column:unlocked_at"`
	}

	var rows []row
	err := r.db.WithContext(ctx).
		Table("achievements a").
		Select("a.*, ua.unlocked_at").
		Joins("LEFT JOIN user_achievements ua ON ua.achievement_id = a.id AND ua.user_id = ?", userID).
		Order("a.tier, a.xp_reward").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	achievements := make([]domain.Achievement, len(rows))
	for i, r := range rows {
		achievements[i] = r.Achievement
		achievements[i].UnlockedAt = r.UnlockedAt
	}
	return achievements, nil
}

func (r *achievementRepo) Unlock(ctx context.Context, userID, achievementID string) error {
	return r.db.WithContext(ctx).
		Exec(`INSERT INTO user_achievements (user_id, achievement_id)
		      VALUES (?, ?) ON CONFLICT (user_id, achievement_id) DO NOTHING`,
			userID, achievementID,
		).Error
}
