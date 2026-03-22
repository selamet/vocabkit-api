package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"
	"github.com/selamet/vocabkit-api/internal/domain"
)

type deckRepo struct{ db *sql.DB }

func (r *deckRepo) GetAll(ctx context.Context, f domain.DeckFilters) ([]domain.Deck, error) {
	args := []any{}
	conds := []string{"1=1"}
	idx := 1

	placeholder := func(v any) string {
		args = append(args, v)
		p := fmt.Sprintf("$%d", idx)
		idx++
		return p
	}

	if f.Query != "" {
		conds = append(conds, fmt.Sprintf(
			"(d.title ILIKE %s OR d.description ILIKE %s)",
			placeholder("%"+f.Query+"%"), placeholder("%"+f.Query+"%"),
		))
	}
	if f.CategoryID != "" {
		conds = append(conds, "d.category_id = "+placeholder(f.CategoryID))
	}
	if f.Language != "" {
		conds = append(conds, "(d.language = "+placeholder(f.Language)+" OR d.target_language = "+placeholder(f.Language)+")")
	}
	if f.AuthorID != "" {
		conds = append(conds, "d.author_id = "+placeholder(f.AuthorID))
	}

	orderBy := "d.created_at DESC"
	switch f.SortBy {
	case "popular":
		orderBy = "d.study_count DESC"
	case "rating":
		orderBy = "d.rating DESC"
	}

	viewerID := f.AuthorID // use as viewer when filtering by author; otherwise NULL
	q := fmt.Sprintf(`
		SELECT d.id, d.author_id, d.title, d.description, d.emoji, d.cover_color,
		       d.visibility, d.category_id, d.language, d.target_language, d.tags,
		       d.card_count, d.study_count, d.rating, d.rating_count,
		       d.created_at, d.updated_at,
		       EXISTS(
		           SELECT 1 FROM deck_favorites df
		           WHERE df.deck_id = d.id AND df.user_id = %s
		       ) AS is_favorited
		FROM decks d
		WHERE %s
		ORDER BY %s`,
		placeholder(viewerID),
		strings.Join(conds, " AND "),
		orderBy,
	)

	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var decks []domain.Deck
	for rows.Next() {
		d, err := scanDeckRow(rows)
		if err != nil {
			return nil, err
		}
		decks = append(decks, *d)
	}
	return decks, rows.Err()
}

func (r *deckRepo) GetByID(ctx context.Context, id string) (*domain.Deck, error) {
	const q = `
		SELECT id, author_id, title, description, emoji, cover_color,
		       visibility, category_id, language, target_language, tags,
		       card_count, study_count, rating, rating_count,
		       created_at, updated_at, false AS is_favorited
		FROM decks WHERE id = $1`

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
	return scanDeckRow(rows)
}

func (r *deckRepo) GetByAuthorID(ctx context.Context, authorID string) ([]domain.Deck, error) {
	return r.GetAll(ctx, domain.DeckFilters{AuthorID: authorID})
}

func (r *deckRepo) Create(ctx context.Context, d *domain.Deck) error {
	const q = `
		INSERT INTO decks
			(id, author_id, title, description, emoji, cover_color, visibility,
			 category_id, language, target_language, tags, card_count, study_count,
			 rating, rating_count, created_at, updated_at)
		VALUES
			($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17)`

	_, err := r.db.ExecContext(ctx, q,
		d.ID, d.AuthorID, d.Title, d.Description, d.Emoji, d.CoverColor,
		d.Visibility, d.CategoryID, d.Language, d.TargetLanguage,
		pq.Array(d.Tags), d.CardCount, d.StudyCount,
		d.Rating, d.RatingCount, d.CreatedAt, d.UpdatedAt,
	)
	return err
}

func (r *deckRepo) Update(ctx context.Context, d *domain.Deck) error {
	const q = `
		UPDATE decks SET
			title           = $1,
			description     = $2,
			emoji           = $3,
			cover_color     = $4,
			visibility      = $5,
			category_id     = $6,
			language        = $7,
			target_language = $8,
			tags            = $9,
			card_count      = $10,
			study_count     = $11,
			rating          = $12,
			rating_count    = $13,
			updated_at      = $14
		WHERE id = $15`

	res, err := r.db.ExecContext(ctx, q,
		d.Title, d.Description, d.Emoji, d.CoverColor, d.Visibility,
		d.CategoryID, d.Language, d.TargetLanguage, pq.Array(d.Tags),
		d.CardCount, d.StudyCount, d.Rating, d.RatingCount, time.Now(), d.ID,
	)
	if err != nil {
		return err
	}
	return requireOneRow(res)
}

func (r *deckRepo) Delete(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM decks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	return requireOneRow(res)
}

func (r *deckRepo) IsFavorited(ctx context.Context, userID, deckID string) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM deck_favorites WHERE user_id=$1 AND deck_id=$2)`,
		userID, deckID,
	).Scan(&exists)
	return exists, err
}

func (r *deckRepo) ToggleFavorite(ctx context.Context, userID, deckID string) (bool, error) {
	favorited, err := r.IsFavorited(ctx, userID, deckID)
	if err != nil {
		return false, err
	}

	if favorited {
		_, err = r.db.ExecContext(ctx,
			`DELETE FROM deck_favorites WHERE user_id=$1 AND deck_id=$2`, userID, deckID,
		)
		return false, err
	}

	_, err = r.db.ExecContext(ctx,
		`INSERT INTO deck_favorites (user_id, deck_id) VALUES ($1,$2)`, userID, deckID,
	)
	return true, err
}

func scanDeckRow(rows *sql.Rows) (*domain.Deck, error) {
	var d domain.Deck
	var isFavorited bool
	err := rows.Scan(
		&d.ID, &d.AuthorID, &d.Title, &d.Description, &d.Emoji, &d.CoverColor,
		&d.Visibility, &d.CategoryID, &d.Language, &d.TargetLanguage,
		pq.Array(&d.Tags), &d.CardCount, &d.StudyCount,
		&d.Rating, &d.RatingCount, &d.CreatedAt, &d.UpdatedAt,
		&isFavorited,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	_ = isFavorited // available for future use in response enrichment
	return &d, err
}
