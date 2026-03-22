package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type cardRepo struct{ db *sql.DB }

func (r *cardRepo) GetByDeckID(ctx context.Context, deckID string) ([]domain.Card, error) {
	const q = `
		SELECT id, deck_id, front, back, hint, position, mastery_level,
		       next_review_at, ease_factor, interval_days, review_count, created_at, updated_at
		FROM cards WHERE deck_id = $1 ORDER BY position`

	rows, err := r.db.QueryContext(ctx, q, deckID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cards []domain.Card
	for rows.Next() {
		c, err := scanCard(rows)
		if err != nil {
			return nil, err
		}
		cards = append(cards, *c)
	}
	return cards, rows.Err()
}

func (r *cardRepo) GetByID(ctx context.Context, id string) (*domain.Card, error) {
	const q = `
		SELECT id, deck_id, front, back, hint, position, mastery_level,
		       next_review_at, ease_factor, interval_days, review_count, created_at, updated_at
		FROM cards WHERE id = $1`

	rows, err := r.db.QueryContext(ctx, q, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, domain.ErrNotFound
	}
	return scanCard(rows)
}

func (r *cardRepo) Create(ctx context.Context, c *domain.Card) error {
	const q = `
		INSERT INTO cards
			(id, deck_id, front, back, hint, position, mastery_level,
			 next_review_at, ease_factor, interval_days, review_count, created_at, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`

	_, err := r.db.ExecContext(ctx, q,
		c.ID, c.DeckID, c.Front, c.Back, c.Hint, c.Position, c.MasteryLevel,
		c.NextReviewAt, c.EaseFactor, c.IntervalDays, c.ReviewCount,
		c.CreatedAt, c.UpdatedAt,
	)
	return err
}

func (r *cardRepo) Update(ctx context.Context, c *domain.Card) error {
	const q = `
		UPDATE cards SET
			front          = $1,
			back           = $2,
			hint           = $3,
			position       = $4,
			mastery_level  = $5,
			next_review_at = $6,
			ease_factor    = $7,
			interval_days  = $8,
			review_count   = $9,
			updated_at     = $10
		WHERE id = $11`

	res, err := r.db.ExecContext(ctx, q,
		c.Front, c.Back, c.Hint, c.Position, c.MasteryLevel,
		c.NextReviewAt, c.EaseFactor, c.IntervalDays, c.ReviewCount,
		time.Now(), c.ID,
	)
	if err != nil {
		return err
	}
	return requireOneRow(res)
}

func (r *cardRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM cards WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return requireOneRow(res)
}

func (r *cardRepo) BulkUpsert(ctx context.Context, deckID string, cards []domain.Card) error {
	if len(cards) == 0 {
		return nil
	}

	const cols = 13
	placeholders := make([]string, len(cards))
	args := make([]any, 0, len(cards)*cols)

	for i, c := range cards {
		base := i * cols
		placeholders[i] = fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			base+1, base+2, base+3, base+4, base+5, base+6, base+7,
			base+8, base+9, base+10, base+11, base+12, base+13,
		)
		args = append(args,
			c.ID, deckID, c.Front, c.Back, c.Hint, c.Position, c.MasteryLevel,
			c.NextReviewAt, c.EaseFactor, c.IntervalDays, c.ReviewCount,
			c.CreatedAt, time.Now(),
		)
	}

	q := fmt.Sprintf(`
		INSERT INTO cards
			(id, deck_id, front, back, hint, position, mastery_level,
			 next_review_at, ease_factor, interval_days, review_count, created_at, updated_at)
		VALUES %s
		ON CONFLICT (id) DO UPDATE SET
			front          = EXCLUDED.front,
			back           = EXCLUDED.back,
			hint           = EXCLUDED.hint,
			position       = EXCLUDED.position,
			mastery_level  = EXCLUDED.mastery_level,
			next_review_at = EXCLUDED.next_review_at,
			ease_factor    = EXCLUDED.ease_factor,
			interval_days  = EXCLUDED.interval_days,
			review_count   = EXCLUDED.review_count,
			updated_at     = EXCLUDED.updated_at`,
		strings.Join(placeholders, ","),
	)

	_, err := r.db.ExecContext(ctx, q, args...)
	return err
}

func scanCard(rows *sql.Rows) (*domain.Card, error) {
	var c domain.Card
	err := rows.Scan(
		&c.ID, &c.DeckID, &c.Front, &c.Back, &c.Hint, &c.Position, &c.MasteryLevel,
		&c.NextReviewAt, &c.EaseFactor, &c.IntervalDays, &c.ReviewCount,
		&c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &c, err
}
