package postgres

import (
	"database/sql"
	"fmt"

	"github.com/selamet/vocabkit-api/internal/domain"
)

func NewUserRepo(db *sql.DB) domain.UserRepository         { return &userRepo{db} }
func NewDeckRepo(db *sql.DB) domain.DeckRepository         { return &deckRepo{db} }
func NewCardRepo(db *sql.DB) domain.CardRepository         { return &cardRepo{db} }
func NewSessionRepo(db *sql.DB) domain.SessionRepository   { return &sessionRepo{db} }
func NewAchievementRepo(db *sql.DB) domain.AchievementRepository { return &achievementRepo{db} }
func NewCategoryRepo(db *sql.DB) domain.CategoryRepository { return &categoryRepo{db} }

// requireOneRow returns domain.ErrNotFound when no rows were affected.
func requireOneRow(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return fmt.Errorf("%w", domain.ErrNotFound)
	}
	return nil
}
