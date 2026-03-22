package postgres

import (
	"errors"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

func NewUserRepo(db *gorm.DB) domain.UserRepository         { return &userRepo{db} }
func NewDeckRepo(db *gorm.DB) domain.DeckRepository         { return &deckRepo{db} }
func NewCardRepo(db *gorm.DB) domain.CardRepository         { return &cardRepo{db} }
func NewSessionRepo(db *gorm.DB) domain.SessionRepository   { return &sessionRepo{db} }
func NewAchievementRepo(db *gorm.DB) domain.AchievementRepository { return &achievementRepo{db} }
func NewCategoryRepo(db *gorm.DB) domain.CategoryRepository { return &categoryRepo{db} }

func mapErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}
