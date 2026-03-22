package service

import (
	"context"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type ProfileResponse struct {
	User           *domain.User          `json:"user"`
	Achievements   []domain.Achievement  `json:"achievements"`
	RecentSessions []domain.StudySession `json:"recentSessions"`
}

type ProfileService struct {
	users        domain.UserRepository
	achievements domain.AchievementRepository
	sessions     domain.SessionRepository
}

func NewProfileService(
	users domain.UserRepository,
	achievements domain.AchievementRepository,
	sessions domain.SessionRepository,
) *ProfileService {
	return &ProfileService{users: users, achievements: achievements, sessions: sessions}
}

func (s *ProfileService) GetProfile(ctx context.Context, userID string) (*ProfileResponse, error) {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	achievements, err := s.achievements.GetByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	sessions, err := s.sessions.GetByUserID(ctx, userID, 10)
	if err != nil {
		return nil, err
	}

	return &ProfileResponse{
		User:           user,
		Achievements:   achievements,
		RecentSessions: sessions,
	}, nil
}
