package service

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type UserService struct {
	db *gorm.DB
}

func NewUserService(db *gorm.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) GetMe(ctx context.Context, userID string) (*domain.User, error) {
	var user domain.User
	err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

type UpdateMeRequest struct {
	Name   string `json:"name"`
	Bio    string `json:"bio"`
	Avatar string `json:"avatar"`
}

func (s *UserService) UpdateMe(ctx context.Context, userID string, req UpdateMeRequest) (*domain.User, error) {
	var user domain.User
	if err := s.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Bio != "" {
		user.Bio = req.Bio
	}
	if req.Avatar != "" {
		user.Avatar = req.Avatar
	}
	user.UpdatedAt = time.Now()

	if err := s.db.WithContext(ctx).Save(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// RecalculateStats recomputes deck_count and cards_learned from the DB
// and persists the updated values. Call after deck/card mutations or session completion.
func (s *UserService) RecalculateStats(ctx context.Context, userID string) error {
	var deckCount int64
	if err := s.db.WithContext(ctx).Model(&domain.Deck{}).
		Where("author_id = ?", userID).Count(&deckCount).Error; err != nil {
		return err
	}

	var learnedCount int64
	if err := s.db.WithContext(ctx).Model(&domain.Card{}).
		Joins("JOIN decks ON decks.id = cards.deck_id").
		Where("decks.author_id = ? AND cards.mastery_level > 0", userID).
		Count(&learnedCount).Error; err != nil {
		return err
	}

	return s.db.WithContext(ctx).Model(&domain.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"deck_count":    deckCount,
			"cards_learned": learnedCount,
			"updated_at":    time.Now(),
		}).Error
}
