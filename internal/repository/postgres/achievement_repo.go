package postgres

import (
	"context"
	"database/sql"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type achievementRepo struct{ db *sql.DB }

func (r *achievementRepo) GetAll(ctx context.Context) ([]domain.Achievement, error) {
	const q = `
		SELECT id, title, description, icon, tier, xp_reward,
		       condition_type, condition_value
		FROM achievements
		ORDER BY tier, xp_reward`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var achievements []domain.Achievement
	for rows.Next() {
		a, err := scanAchievement(rows)
		if err != nil {
			return nil, err
		}
		achievements = append(achievements, *a)
	}
	return achievements, rows.Err()
}

func (r *achievementRepo) GetByUserID(ctx context.Context, userID string) ([]domain.Achievement, error) {
	const q = `
		SELECT a.id, a.title, a.description, a.icon, a.tier, a.xp_reward,
		       a.condition_type, a.condition_value, ua.unlocked_at
		FROM achievements a
		LEFT JOIN user_achievements ua
		       ON ua.achievement_id = a.id AND ua.user_id = $1
		ORDER BY a.tier, a.xp_reward`

	rows, err := r.db.QueryContext(ctx, q, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var achievements []domain.Achievement
	for rows.Next() {
		var a domain.Achievement
		if err := rows.Scan(
			&a.ID, &a.Title, &a.Description, &a.Icon, &a.Tier, &a.XPReward,
			&a.ConditionType, &a.ConditionValue, &a.UnlockedAt,
		); err != nil {
			return nil, err
		}
		achievements = append(achievements, a)
	}
	return achievements, rows.Err()
}

func (r *achievementRepo) Unlock(ctx context.Context, userID, achievementID string) error {
	const q = `
		INSERT INTO user_achievements (user_id, achievement_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, achievement_id) DO NOTHING`

	_, err := r.db.ExecContext(ctx, q, userID, achievementID)
	return err
}

func scanAchievement(rows *sql.Rows) (*domain.Achievement, error) {
	var a domain.Achievement
	err := rows.Scan(
		&a.ID, &a.Title, &a.Description, &a.Icon, &a.Tier, &a.XPReward,
		&a.ConditionType, &a.ConditionValue,
	)
	return &a, err
}
