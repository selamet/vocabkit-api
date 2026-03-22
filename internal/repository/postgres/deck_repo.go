package postgres

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type deckRepo struct{ db *gorm.DB }

func (r *deckRepo) GetAll(ctx context.Context, f domain.DeckFilters) ([]domain.Deck, error) {
	q := r.db.WithContext(ctx).Model(&domain.Deck{})

	if f.Query != "" {
		q = q.Where("title ILIKE ? OR description ILIKE ?", "%"+f.Query+"%", "%"+f.Query+"%")
	}
	if f.CategoryID != "" {
		q = q.Where("category_id = ?", f.CategoryID)
	}
	if f.Language != "" {
		q = q.Where("language = ? OR target_language = ?", f.Language, f.Language)
	}
	if f.AuthorID != "" {
		q = q.Where("author_id = ?", f.AuthorID)
	}

	switch f.SortBy {
	case "popular":
		q = q.Order("study_count DESC")
	case "rating":
		q = q.Order("rating DESC")
	default:
		q = q.Order("created_at DESC")
	}

	var decks []domain.Deck
	if err := q.Find(&decks).Error; err != nil {
		return nil, err
	}
	return decks, nil
}

func (r *deckRepo) GetByID(ctx context.Context, id string) (*domain.Deck, error) {
	var d domain.Deck
	err := r.db.WithContext(ctx).First(&d, "id = ?", id).Error
	if err != nil {
		return nil, mapErr(err)
	}
	return &d, nil
}

func (r *deckRepo) GetByAuthorID(ctx context.Context, authorID string) ([]domain.Deck, error) {
	return r.GetAll(ctx, domain.DeckFilters{AuthorID: authorID})
}

func (r *deckRepo) Create(ctx context.Context, d *domain.Deck) error {
	return r.db.WithContext(ctx).Create(d).Error
}

func (r *deckRepo) Update(ctx context.Context, d *domain.Deck) error {
	d.UpdatedAt = time.Now()
	res := r.db.WithContext(ctx).Model(d).Updates(d)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *deckRepo) Delete(ctx context.Context, id string) error {
	res := r.db.WithContext(ctx).Delete(&domain.Deck{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *deckRepo) IsFavorited(ctx context.Context, userID, deckID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("deck_favorites").
		Where("user_id = ? AND deck_id = ?", userID, deckID).
		Count(&count).Error
	return count > 0, err
}

func (r *deckRepo) ToggleFavorite(ctx context.Context, userID, deckID string) (bool, error) {
	favorited, err := r.IsFavorited(ctx, userID, deckID)
	if err != nil {
		return false, err
	}

	if favorited {
		err = r.db.WithContext(ctx).
			Exec("DELETE FROM deck_favorites WHERE user_id = ? AND deck_id = ?", userID, deckID).
			Error
		return false, err
	}

	err = r.db.WithContext(ctx).
		Exec("INSERT INTO deck_favorites (user_id, deck_id) VALUES (?, ?)", userID, deckID).
		Error
	return true, err
}
