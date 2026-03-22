package service

import (
	"context"
	"time"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type UserService struct {
	users domain.UserRepository
	decks domain.DeckRepository
	cards domain.CardRepository
}

func NewUserService(
	users domain.UserRepository,
	decks domain.DeckRepository,
	cards domain.CardRepository,
) *UserService {
	return &UserService{users: users, decks: decks, cards: cards}
}

func (s *UserService) GetMe(ctx context.Context, userID string) (*domain.User, error) {
	return s.users.GetByID(ctx, userID)
}

type UpdateMeRequest struct {
	Name   string `json:"name"`
	Bio    string `json:"bio"`
	Avatar string `json:"avatar"`
}

func (s *UserService) UpdateMe(ctx context.Context, userID string, req UpdateMeRequest) (*domain.User, error) {
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.Name != "" {
		u.Name = req.Name
	}
	if req.Bio != "" {
		u.Bio = req.Bio
	}
	if req.Avatar != "" {
		u.Avatar = req.Avatar
	}
	u.UpdatedAt = time.Now()

	if err := s.users.Update(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// RecalculateStats recomputes deck_count and cards_learned from the DB
// and persists the updated values. Call after deck/card mutations or session completion.
func (s *UserService) RecalculateStats(ctx context.Context, userID string) error {
	u, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	decks, err := s.decks.GetByAuthorID(ctx, userID)
	if err != nil {
		return err
	}
	u.DeckCount = len(decks)

	learned := 0
	for _, d := range decks {
		cards, err := s.cards.GetByDeckID(ctx, d.ID)
		if err != nil {
			return err
		}
		for _, c := range cards {
			if c.MasteryLevel > 0 {
				learned++
			}
		}
	}
	u.CardsLearned = learned
	u.UpdatedAt = time.Now()

	return s.users.Update(ctx, u)
}
