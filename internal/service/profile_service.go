package service

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type ProfileResponse struct {
	User           *domain.User          `json:"user"`
	Achievements   []domain.Achievement  `json:"achievements"`
	RecentSessions []domain.StudySession `json:"recentSessions"`
}

type ProfileService struct {
	db *gorm.DB
}

func NewProfileService(db *gorm.DB) *ProfileService {
	return &ProfileService{db: db}
}

func (s *ProfileService) GetProfile(ctx context.Context, userID string) (*ProfileResponse, error) {
	var user domain.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	type achievementRow struct {
		domain.Achievement
		UnlockedAt *time.Time `gorm:"column:unlocked_at"`
	}
	var rows []achievementRow
	if err := s.db.WithContext(ctx).
		Table("achievements a").
		Select("a.*, ua.unlocked_at").
		Joins("LEFT JOIN user_achievements ua ON ua.achievement_id = a.id AND ua.user_id = ?", userID).
		Order("a.tier, a.xp_reward").
		Scan(&rows).Error; err != nil {
		return nil, err
	}

	achievements := make([]domain.Achievement, len(rows))
	for i, r := range rows {
		achievements[i] = r.Achievement
		achievements[i].UnlockedAt = r.UnlockedAt
	}

	var sessions []domain.StudySession
	if err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("completed_at DESC").
		Limit(10).
		Find(&sessions).Error; err != nil {
		return nil, err
	}

	return &ProfileResponse{
		User:           &user,
		Achievements:   achievements,
		RecentSessions: sessions,
	}, nil
}
