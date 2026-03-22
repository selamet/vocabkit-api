package postgres

import (
	"context"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type cardRepo struct{ db *gorm.DB }

func (r *cardRepo) GetByDeckID(ctx context.Context, deckID string) ([]domain.Card, error) {
	var cards []domain.Card
	err := r.db.WithContext(ctx).
		Where("deck_id = ?", deckID).
		Order("position").
		Find(&cards).Error
	return cards, err
}

func (r *cardRepo) GetByID(ctx context.Context, id string) (*domain.Card, error) {
	var c domain.Card
	err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &c, nil
}

func (r *cardRepo) Create(ctx context.Context, c *domain.Card) error {
	return r.db.WithContext(ctx).Create(c).Error
}

func (r *cardRepo) Update(ctx context.Context, c *domain.Card) error {
	res := r.db.WithContext(ctx).Model(c).Updates(c)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *cardRepo) Delete(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Delete(&domain.Card{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *cardRepo) BulkUpsert(ctx context.Context, deckID string, cards []domain.Card) error {
	if len(cards) == 0 {
		return nil
	}

	for i := range cards {
		cards[i].DeckID = deckID
	}

	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{
				"front", "back", "hint", "position", "mastery_level",
				"next_review_at", "ease_factor", "interval_days",
				"review_count", "updated_at",
			}),
		}).
		Create(&cards).Error
}
