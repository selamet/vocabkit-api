package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type userRepo struct{ db *sql.DB }

func (r *userRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	const q = `
		SELECT id, email, name, password_hash, avatar, bio, level, level_progress,
		       points, streak, cards_learned, deck_count, last_study_at, joined_at, updated_at
		FROM users WHERE id = $1`

	row := r.db.QueryRowContext(ctx, q, id)
	return scanUser(row)
}

func (r *userRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, name, password_hash, avatar, bio, level, level_progress,
		       points, streak, cards_learned, deck_count, last_study_at, joined_at, updated_at
		FROM users WHERE email = $1`

	row := r.db.QueryRowContext(ctx, q, email)
	return scanUser(row)
}

func (r *userRepo) Create(ctx context.Context, u *domain.User) error {
	const q = `
		INSERT INTO users
			(id, email, name, password_hash, avatar, bio, level, level_progress,
			 points, streak, cards_learned, deck_count, last_study_at, joined_at, updated_at)
		VALUES
			($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`

	_, err := r.db.ExecContext(ctx, q,
		u.ID, u.Email, u.Name, u.PasswordHash, u.Avatar, u.Bio,
		u.Level, u.LevelProgress, u.Points, u.Streak, u.CardsLearned,
		u.DeckCount, u.LastStudyAt, u.JoinedAt, u.UpdatedAt,
	)
	return err
}

func (r *userRepo) Update(ctx context.Context, u *domain.User) error {
	const q = `
		UPDATE users SET
			email          = $1,
			name           = $2,
			password_hash  = $3,
			avatar         = $4,
			bio            = $5,
			level          = $6,
			level_progress = $7,
			points         = $8,
			streak         = $9,
			cards_learned  = $10,
			deck_count     = $11,
			last_study_at  = $12,
			updated_at     = $13
		WHERE id = $14`

	res, err := r.db.ExecContext(ctx, q,
		u.Email, u.Name, u.PasswordHash, u.Avatar, u.Bio,
		u.Level, u.LevelProgress, u.Points, u.Streak, u.CardsLearned,
		u.DeckCount, u.LastStudyAt, time.Now(), u.ID,
	)
	if err != nil {
		return err
	}
	return requireOneRow(res)
}

func scanUser(row *sql.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Email, &u.Name, &u.PasswordHash, &u.Avatar, &u.Bio,
		&u.Level, &u.LevelProgress, &u.Points, &u.Streak, &u.CardsLearned,
		&u.DeckCount, &u.LastStudyAt, &u.JoinedAt, &u.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
