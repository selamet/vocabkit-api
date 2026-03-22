package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
	"github.com/selamet/vocabkit-api/internal/spacedrep"
	"github.com/selamet/vocabkit-api/internal/xp"
)

type SessionService struct {
	db          *gorm.DB
	achieveSvc  *AchievementService
}

func NewSessionService(db *gorm.DB, achieveSvc *AchievementService) *SessionService {
	return &SessionService{db: db, achieveSvc: achieveSvc}
}

// — Request / Response types —

type CardResult struct {
	CardID    string `json:"cardId"    binding:"required"`
	Rating    string `json:"rating"    binding:"required,oneof=again hard good easy"`
	TimeSpent int    `json:"timeSpent" binding:"min=0"`
}

type CompleteSessionRequest struct {
	DeckID       string       `json:"deckId"       binding:"required"`
	DeckTitle    string       `json:"deckTitle"    binding:"required,min=1,max=200"`
	Mode         string       `json:"mode"         binding:"required,oneof=flashcards quiz match write"`
	CorrectCount int          `json:"correctCount" binding:"min=0"`
	WrongCount   int          `json:"wrongCount"   binding:"min=0"`
	SkippedCount int          `json:"skippedCount" binding:"min=0"`
	Duration     int          `json:"duration"     binding:"min=0"`
	CardResults  []CardResult `json:"cardResults"`
}

type CompleteSessionResponse struct {
	Session         domain.StudySession  `json:"session"`
	XPEarned        int                  `json:"xpEarned"`
	NewAchievements []domain.Achievement `json:"newAchievements"`
	LevelUp         bool                 `json:"levelUp"`
}

// — Methods —

func (s *SessionService) Complete(ctx context.Context, userID string, req CompleteSessionRequest) (*CompleteSessionResponse, error) {
	xpEarned := xp.Calculate(req.CorrectCount, req.WrongCount, req.SkippedCount)

	// fetch user for streak / level comparison
	var user domain.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	oldLevel, _ := xp.Level(user.Points)

	session := domain.StudySession{
		ID:           uuid.NewString(),
		UserID:       userID,
		DeckID:       req.DeckID,
		DeckTitle:    req.DeckTitle,
		Mode:         req.Mode,
		CorrectCount: req.CorrectCount,
		WrongCount:   req.WrongCount,
		SkippedCount: req.SkippedCount,
		Duration:     req.Duration,
		XPEarned:     xpEarned,
		CompletedAt:  time.Now(),
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. save session
		if err := tx.Create(&session).Error; err != nil {
			return err
		}

		// 2. apply SM-2 to each card result
		if err := applyCardReviews(ctx, tx, req.CardResults); err != nil {
			return err
		}

		// 3. increment deck study count
		if err := tx.Model(&domain.Deck{}).Where("id = ?", req.DeckID).
			UpdateColumn("study_count", gorm.Expr("study_count + 1")).Error; err != nil {
			return err
		}

		// 4. recalc cards_learned
		if err := recalcUserStats(ctx, tx, userID); err != nil {
			return err
		}

		// 5. update streak, points, level, last_study_at
		newStreak := computeStreak(user.LastStudyAt, user.Streak)
		newPoints := user.Points + xpEarned
		newLevel, newProgress := xp.Level(newPoints)
		now := time.Now()

		return tx.Model(&domain.User{}).Where("id = ?", userID).Updates(map[string]any{
			"points":         newPoints,
			"streak":         newStreak,
			"level":          newLevel,
			"level_progress": newProgress,
			"last_study_at":  now,
			"updated_at":     now,
		}).Error
	})
	if err != nil {
		return nil, err
	}

	// 6. check and unlock achievements (best-effort, outside main tx)
	newAchievements, _ := s.achieveSvc.CheckAndUnlock(ctx, userID)
	if newAchievements == nil {
		newAchievements = []domain.Achievement{}
	}

	// 7. detect level-up
	var updatedUser domain.User
	s.db.WithContext(ctx).Select("points").First(&updatedUser, "id = ?", userID)
	newLevel, _ := xp.Level(updatedUser.Points)
	levelUp := newLevel != oldLevel

	return &CompleteSessionResponse{
		Session:         session,
		XPEarned:        xpEarned,
		NewAchievements: newAchievements,
		LevelUp:         levelUp,
	}, nil
}

func (s *SessionService) GetByUserID(ctx context.Context, userID string, limit int) ([]domain.StudySession, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	var sessions []domain.StudySession
	err := s.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("completed_at DESC").
		Limit(limit).
		Find(&sessions).Error
	return sessions, err
}

func (s *SessionService) GetRecent(ctx context.Context, userID string) ([]domain.StudySession, error) {
	return s.GetByUserID(ctx, userID, 3)
}

// — Helpers —

func applyCardReviews(ctx context.Context, tx *gorm.DB, results []CardResult) error {
	if len(results) == 0 {
		return nil
	}

	ids := make([]string, len(results))
	for i, r := range results {
		ids[i] = r.CardID
	}

	var cards []domain.Card
	if err := tx.WithContext(ctx).Where("id IN ?", ids).Find(&cards).Error; err != nil {
		return err
	}

	cardMap := make(map[string]*domain.Card, len(cards))
	for i := range cards {
		cardMap[cards[i].ID] = &cards[i]
	}

	for _, result := range results {
		card, ok := cardMap[result.CardID]
		if !ok {
			continue
		}
		spacedrep.Review(card, result.Rating)

		if err := tx.WithContext(ctx).Model(card).Updates(map[string]any{
			"mastery_level":  card.MasteryLevel,
			"interval_days":  card.IntervalDays,
			"ease_factor":    card.EaseFactor,
			"next_review_at": card.NextReviewAt,
			"review_count":   card.ReviewCount,
			"updated_at":     card.UpdatedAt,
		}).Error; err != nil {
			return err
		}
	}
	return nil
}

func computeStreak(lastStudyAt *time.Time, current int) int {
	now := time.Now()
	today := now.Truncate(24 * time.Hour)

	if lastStudyAt == nil {
		return 1
	}

	lastDay := lastStudyAt.Truncate(24 * time.Hour)
	yesterday := today.Add(-24 * time.Hour)

	switch {
	case lastDay.Equal(today):
		return current // already studied today, no change
	case lastDay.Equal(yesterday):
		return current + 1
	default:
		return 1
	}
}
