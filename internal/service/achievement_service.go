package service

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type AchievementService struct {
	db *gorm.DB
}

func NewAchievementService(db *gorm.DB) *AchievementService {
	return &AchievementService{db: db}
}

type AchievementResponse struct {
	domain.Achievement
	UnlockedAt *time.Time `json:"unlockedAt"`
}

// GetAll returns every achievement with unlockedAt populated if earned by the user.
func (s *AchievementService) GetAll(ctx context.Context, userID string) ([]AchievementResponse, error) {
	type row struct {
		domain.Achievement
		UnlockedAt *time.Time `gorm:"column:unlocked_at"`
	}

	var rows []row
	err := s.db.WithContext(ctx).
		Table("achievements a").
		Select("a.*, ua.unlocked_at").
		Joins("LEFT JOIN user_achievements ua ON ua.achievement_id = a.id AND ua.user_id = ?", userID).
		Order("a.tier, a.xp_reward").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]AchievementResponse, len(rows))
	for i, r := range rows {
		result[i] = AchievementResponse{
			Achievement: r.Achievement,
			UnlockedAt:  r.UnlockedAt,
		}
	}
	return result, nil
}

// CheckAndUnlock evaluates unearned achievements against the user's current stats,
// unlocks matching ones, awards xp_reward for each, and returns newly unlocked achievements.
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
	totalXP := 0

	for _, a := range unearned {
		if !meetsCondition(a, user, int(sessionCount)) {
			continue
		}

		ua := domain.UserAchievement{UserID: userID, AchievementID: a.ID}
		if err := s.db.WithContext(ctx).Where(ua).FirstOrCreate(&ua).Error; err != nil {
			return nil, err
		}

		newly = append(newly, a)
		totalXP += a.XPReward
	}

	// award accumulated XP in one update
	if totalXP > 0 {
		if err := s.db.WithContext(ctx).Model(&domain.User{}).
			Where("id = ?", userID).
			UpdateColumn("points", gorm.Expr("points + ?", totalXP)).Error; err != nil {
			return nil, err
		}
	}

	if newly == nil {
		newly = []domain.Achievement{}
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
	case "decks_created":
		return u.DeckCount >= a.ConditionValue
	case "points":
		return u.Points >= a.ConditionValue
	default:
		return false
	}
}
