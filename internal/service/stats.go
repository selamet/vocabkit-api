package service

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

// recalcUserStats recomputes deck_count and cards_learned for a user
// using the provided db handle (supports both plain *gorm.DB and transaction).
func recalcUserStats(ctx context.Context, db *gorm.DB, userID string) error {
	var deckCount int64
	if err := db.WithContext(ctx).Model(&domain.Deck{}).
		Where("author_id = ?", userID).Count(&deckCount).Error; err != nil {
		return err
	}

	var learnedCount int64
	if err := db.WithContext(ctx).Model(&domain.Card{}).
		Joins("JOIN decks ON decks.id = cards.deck_id").
		Where("decks.author_id = ? AND cards.mastery_level > 0", userID).
		Count(&learnedCount).Error; err != nil {
		return err
	}

	return db.WithContext(ctx).Model(&domain.User{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"deck_count":    deckCount,
			"cards_learned": learnedCount,
			"updated_at":    time.Now(),
		}).Error
}
