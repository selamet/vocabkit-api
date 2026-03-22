package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/selamet/vocabkit-api/internal/domain"
	"github.com/selamet/vocabkit-api/internal/spacedrep"
)

type CardService struct {
	db *gorm.DB
}

func NewCardService(db *gorm.DB) *CardService {
	return &CardService{db: db}
}

// — Request types —

type CreateCardRequest struct {
	Front    string `json:"front"    binding:"required,min=1,max=1000"`
	Back     string `json:"back"     binding:"required,min=1,max=1000"`
	Hint     string `json:"hint"     binding:"omitempty,max=500"`
	Position int    `json:"position"`
}

type UpdateCardRequest struct {
	Front    *string `json:"front"    binding:"omitempty,min=1,max=1000"`
	Back     *string `json:"back"     binding:"omitempty,min=1,max=1000"`
	Hint     *string `json:"hint"     binding:"omitempty,max=500"`
	Position *int    `json:"position"`
}

type BulkUpsertItem struct {
	ID       string `json:"id"`
	Front    string `json:"front"    binding:"required,min=1,max=1000"`
	Back     string `json:"back"     binding:"required,min=1,max=1000"`
	Hint     string `json:"hint"     binding:"omitempty,max=500"`
	Position int    `json:"position"`
}

type BulkUpsertRequest struct {
	Cards []BulkUpsertItem `json:"cards" binding:"required"`
}

type ReviewRequest struct {
	Rating string `json:"rating" binding:"required,oneof=again hard good easy"`
}

type ReviewResponse struct {
	Card      domain.Card `json:"card"`
	XPEarned  int         `json:"xpEarned"`
}

// — Methods —

func (s *CardService) GetByDeckID(ctx context.Context, deckID, userID string) ([]domain.Card, error) {
	if err := s.assertDeckAccess(ctx, deckID, userID); err != nil {
		return nil, err
	}
	var cards []domain.Card
	err := s.db.WithContext(ctx).
		Where("deck_id = ?", deckID).
		Order("position").
		Find(&cards).Error
	return cards, err
}

func (s *CardService) Create(ctx context.Context, deckID, userID string, req CreateCardRequest) (*domain.Card, error) {
	if err := s.assertDeckOwner(ctx, deckID, userID); err != nil {
		return nil, err
	}

	card := domain.Card{
		ID:           uuid.NewString(),
		DeckID:       deckID,
		Front:        req.Front,
		Back:         req.Back,
		Hint:         req.Hint,
		Position:     req.Position,
		EaseFactor:   2.50,
		NextReviewAt: time.Now(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&card).Error; err != nil {
			return err
		}
		return tx.Model(&domain.Deck{}).Where("id = ?", deckID).
			UpdateColumn("card_count", gorm.Expr("card_count + 1")).Error
	})
	if err != nil {
		return nil, err
	}
	return &card, nil
}

func (s *CardService) Update(ctx context.Context, cardID, userID string, req UpdateCardRequest) (*domain.Card, error) {
	var card domain.Card
	if err := s.db.WithContext(ctx).First(&card, "id = ?", cardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if err := s.assertDeckOwner(ctx, card.DeckID, userID); err != nil {
		return nil, err
	}

	updates := map[string]any{"updated_at": time.Now()}
	if req.Front != nil {
		updates["front"] = *req.Front
	}
	if req.Back != nil {
		updates["back"] = *req.Back
	}
	if req.Hint != nil {
		updates["hint"] = *req.Hint
	}
	if req.Position != nil {
		updates["position"] = *req.Position
	}

	if err := s.db.WithContext(ctx).Model(&card).Updates(updates).Error; err != nil {
		return nil, err
	}
	return &card, nil
}

func (s *CardService) Delete(ctx context.Context, cardID, userID string) error {
	var card domain.Card
	if err := s.db.WithContext(ctx).First(&card, "id = ?", cardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrNotFound
		}
		return err
	}

	if err := s.assertDeckOwner(ctx, card.DeckID, userID); err != nil {
		return err
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&card).Error; err != nil {
			return err
		}
		return tx.Model(&domain.Deck{}).Where("id = ?", card.DeckID).
			UpdateColumn("card_count", gorm.Expr("GREATEST(card_count - 1, 0)")).Error
	})
}

func (s *CardService) BulkUpsert(ctx context.Context, deckID, userID string, req BulkUpsertRequest) ([]domain.Card, error) {
	if err := s.assertDeckOwner(ctx, deckID, userID); err != nil {
		return nil, err
	}

	var result []domain.Card

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// collect existing card IDs for this deck
		var existingIDs []string
		if err := tx.Model(&domain.Card{}).
			Where("deck_id = ?", deckID).
			Pluck("id", &existingIDs).Error; err != nil {
			return err
		}

		// determine which requested IDs are updates vs inserts
		requestedIDs := make(map[string]struct{})
		now := time.Now()

		cards := make([]domain.Card, len(req.Cards))
		for i, item := range req.Cards {
			id := item.ID
			if id == "" {
				id = uuid.NewString()
			} else {
				requestedIDs[id] = struct{}{}
			}
			cards[i] = domain.Card{
				ID:           id,
				DeckID:       deckID,
				Front:        item.Front,
				Back:         item.Back,
				Hint:         item.Hint,
				Position:     item.Position,
				EaseFactor:   2.50,
				NextReviewAt: now,
				CreatedAt:    now,
				UpdatedAt:    now,
			}
		}

		// delete cards not present in request
		toDelete := make([]string, 0)
		for _, eid := range existingIDs {
			if _, kept := requestedIDs[eid]; !kept {
				toDelete = append(toDelete, eid)
			}
		}
		if len(toDelete) > 0 {
			if err := tx.Delete(&domain.Card{}, "id IN ?", toDelete).Error; err != nil {
				return err
			}
		}

		// upsert
		if len(cards) > 0 {
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "id"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"front", "back", "hint", "position", "updated_at",
				}),
			}).Create(&cards).Error; err != nil {
				return err
			}
		}

		// sync card_count
		if err := tx.Model(&domain.Deck{}).Where("id = ?", deckID).
			UpdateColumn("card_count", len(cards)).Error; err != nil {
			return err
		}

		result = cards
		return nil
	})

	return result, err
}

func (s *CardService) Review(ctx context.Context, cardID, userID string, req ReviewRequest) (*ReviewResponse, error) {
	var card domain.Card
	if err := s.db.WithContext(ctx).First(&card, "id = ?", cardID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}

	if err := s.assertDeckOwner(ctx, card.DeckID, userID); err != nil {
		return nil, err
	}

	xp := spacedrep.Review(&card, req.Rating)

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&card).Updates(map[string]any{
			"mastery_level":  card.MasteryLevel,
			"interval_days":  card.IntervalDays,
			"ease_factor":    card.EaseFactor,
			"next_review_at": card.NextReviewAt,
			"review_count":   card.ReviewCount,
			"updated_at":     card.UpdatedAt,
		}).Error; err != nil {
			return err
		}

		// increment points atomically; recalc cards_learned from current DB state
		if err := tx.Model(&domain.User{}).Where("id = ?", userID).
			UpdateColumn("points", gorm.Expr("points + ?", xp)).Error; err != nil {
			return err
		}

		return recalcUserStats(ctx, tx, userID)
	})
	if err != nil {
		return nil, err
	}

	return &ReviewResponse{Card: card, XPEarned: xp}, nil
}

// — Helpers —

func (s *CardService) assertDeckOwner(ctx context.Context, deckID, userID string) error {
	var deck domain.Deck
	if err := s.db.WithContext(ctx).Select("id, author_id").First(&deck, "id = ?", deckID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrNotFound
		}
		return err
	}
	if deck.AuthorID != userID {
		return ErrForbidden
	}
	return nil
}

func (s *CardService) assertDeckAccess(ctx context.Context, deckID, userID string) error {
	var deck domain.Deck
	if err := s.db.WithContext(ctx).Select("id, author_id, visibility").First(&deck, "id = ?", deckID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrNotFound
		}
		return err
	}
	if deck.Visibility != "public" && deck.AuthorID != userID {
		return ErrForbidden
	}
	return nil
}
