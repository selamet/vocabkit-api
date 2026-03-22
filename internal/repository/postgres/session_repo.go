package postgres

import (
	"context"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type sessionRepo struct{ db *gorm.DB }

func (r *sessionRepo) Create(ctx context.Context, s *domain.StudySession) error {
	return r.db.WithContext(ctx).Create(s).Error
}

func (r *sessionRepo) GetByUserID(ctx context.Context, userID string, limit int) ([]domain.StudySession, error) {
	var sessions []domain.StudySession
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("completed_at DESC").
		Limit(limit).
		Find(&sessions).Error
	return sessions, err
}
