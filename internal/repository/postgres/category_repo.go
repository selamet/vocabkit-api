package postgres

import (
	"context"

	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type categoryRepo struct{ db *gorm.DB }

func (r *categoryRepo) GetAll(ctx context.Context) ([]domain.Category, error) {
	var categories []domain.Category
	err := r.db.WithContext(ctx).Order("name").Find(&categories).Error
	return categories, err
}
