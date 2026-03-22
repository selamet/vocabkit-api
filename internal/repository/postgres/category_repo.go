package postgres

import (
	"context"
	"database/sql"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type categoryRepo struct{ db *sql.DB }

func (r *categoryRepo) GetAll(ctx context.Context) ([]domain.Category, error) {
	const q = `SELECT id, name, icon, deck_count FROM categories ORDER BY name`

	rows, err := r.db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []domain.Category
	for rows.Next() {
		var c domain.Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Icon, &c.DeckCount); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}
