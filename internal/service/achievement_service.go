package service

import (
	"context"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type AchievementService struct {
	db *gorm.DB
}

func NewAchievementService(db *gorm.DB) *AchievementService {
	return &AchievementService{db: db}
}

// CheckAndUnlock evaluates all unearned achievements against the user's current
// stats and unlocks any that are newly met. Returns the newly unlocked achievements.
func (s *AchievementService) CheckAndUnlock(ctx context.Context, userID string) ([]domain.Achievement, error) {
	var user domain.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}

	var sessionCount int64
	if err := s.db.WithContext(ctx).Model(&domain.StudySession{}).
		Where("user_id = ?", userID).Count(&sessionCount).Error; err != nil {
		return nil, err
	}

	// fetch achievements not yet unlocked by this user
	var unearned []domain.Achievement
	subquery := s.db.Table("user_achievements").
		Select("achievement_id").
		Where("user_id = ?", userID)

	if err := s.db.WithContext(ctx).
		Where("id NOT IN (?)", subquery).
		Find(&unearned).Error; err != nil {
		return nil, err
	}

	var newly []domain.Achievement
	for _, a := range unearned {
		if meetsCondition(a, user, int(sessionCount)) {
			ua := domain.UserAchievement{UserID: userID, AchievementID: a.ID}
			if err := s.db.WithContext(ctx).
				Where(ua).FirstOrCreate(&ua).Error; err != nil {
				return nil, err
			}
			newly = append(newly, a)
		}
	}

	return newly, nil
}

func meetsCondition(a domain.Achievement, u domain.User, sessionCount int) bool {
	switch a.ConditionType {
	case "streak_days":
		return u.Streak >= a.ConditionValue
	case "cards_learned":
		return u.CardsLearned >= a.ConditionValue
	case "sessions_completed":
		return sessionCount >= a.ConditionValue
	case "points":
		return u.Points >= a.ConditionValue
	default:
		return false
	}
}
