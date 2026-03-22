package postgres

import (
	"context"
	"database/sql"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type sessionRepo struct{ db *sql.DB }

func (r *sessionRepo) Create(ctx context.Context, s *domain.StudySession) error {
	const q = `
		INSERT INTO study_sessions
			(id, user_id, deck_id, deck_title, mode, correct_count, wrong_count,
			 skipped_count, duration, xp_earned, completed_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`

	_, err := r.db.ExecContext(ctx, q,
		s.ID, s.UserID, s.DeckID, s.DeckTitle, s.Mode,
		s.CorrectCount, s.WrongCount, s.SkippedCount,
		s.Duration, s.XPEarned, s.CompletedAt,
	)
	return err
}

func (r *sessionRepo) GetByUserID(ctx context.Context, userID string, limit int) ([]domain.StudySession, error) {
	const q = `
		SELECT id, user_id, deck_id, deck_title, mode, correct_count, wrong_count,
		       skipped_count, duration, xp_earned, completed_at
		FROM study_sessions
		WHERE user_id = $1
		ORDER BY completed_at DESC
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, q, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []domain.StudySession
	for rows.Next() {
		var s domain.StudySession
		if err := rows.Scan(
			&s.ID, &s.UserID, &s.DeckID, &s.DeckTitle, &s.Mode,
			&s.CorrectCount, &s.WrongCount, &s.SkippedCount,
			&s.Duration, &s.XPEarned, &s.CompletedAt,
		); err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}
