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
	Name   string `json:"name"   binding:"omitempty,min=1,max=100"`
	Bio    string `json:"bio"    binding:"omitempty,max=500"`
	Avatar string `json:"avatar" binding:"omitempty,max=500"`
}

func (s *UserService) UpdateMe(ctx context.Context, userID string, req UpdateMeRequest) (*domain.User, error) {
	updates := map[string]any{"updated_at": time.Now()}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Bio != "" {
		updates["bio"] = req.Bio
	}
	if req.Avatar != "" {
		updates["avatar"] = req.Avatar
	}

	res := s.db.WithContext(ctx).Model(&domain.User{}).Where("id = ?", userID).Updates(updates)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, domain.ErrNotFound
	}

	return s.GetMe(ctx, userID)
}

func (s *UserService) RecalculateStats(ctx context.Context, userID string) error {
	return recalcUserStats(ctx, s.db, userID)
}
