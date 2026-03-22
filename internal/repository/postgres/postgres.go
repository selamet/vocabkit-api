package postgres

import (
	"errors"
	"time"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

// DeckFavorite is the GORM model for the deck_favorites junction table.
type DeckFavorite struct {
	UserID    string    `gorm:"primaryKey;type:uuid"`
	DeckID    string    `gorm:"primaryKey;type:uuid"`
	CreatedAt time.Time `gorm:"not null;default:now()"`
}

// UserAchievement is the GORM model for the user_achievements junction table.
type UserAchievement struct {
	UserID        string    `gorm:"primaryKey;type:uuid"`
	AchievementID string    `gorm:"primaryKey;type:uuid"`
	UnlockedAt    time.Time `gorm:"not null;default:now()"`
}

func NewUserRepo(db *gorm.DB) domain.UserRepository               { return &userRepo{db} }
func NewDeckRepo(db *gorm.DB) domain.DeckRepository               { return &deckRepo{db} }
func NewCardRepo(db *gorm.DB) domain.CardRepository               { return &cardRepo{db} }
func NewSessionRepo(db *gorm.DB) domain.SessionRepository         { return &sessionRepo{db} }
func NewAchievementRepo(db *gorm.DB) domain.AchievementRepository { return &achievementRepo{db} }
func NewCategoryRepo(db *gorm.DB) domain.CategoryRepository       { return &categoryRepo{db} }

func mapErr(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.ErrNotFound
	}
	return err
}
