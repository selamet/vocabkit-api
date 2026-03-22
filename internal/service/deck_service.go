package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/selamet/vocabkit-api/internal/domain"
)

type DeckResponse struct {
	domain.Deck
	AuthorName   string `json:"authorName"   gorm:"column:author_name"`
	AuthorAvatar string `json:"authorAvatar" gorm:"column:author_avatar"`
	IsOwned      bool   `json:"isOwned"      gorm:"-"`
	IsFavorited  bool   `json:"isFavorited"  gorm:"column:is_favorited"`
}

type CreateDeckRequest struct {
	Title          string   `json:"title"          binding:"required,min=1,max=200"`
	Description    string   `json:"description"    binding:"omitempty,max=2000"`
	Emoji          string   `json:"emoji"          binding:"omitempty,max=10"`
	CoverColor     string   `json:"coverColor"     binding:"omitempty,max=20"`
	Visibility     string   `json:"visibility"     binding:"omitempty,oneof=public private"`
	CategoryID     *string  `json:"categoryId"`
	Language       string   `json:"language"       binding:"omitempty,max=10"`
	TargetLanguage string   `json:"targetLanguage" binding:"omitempty,max=10"`
	Tags           []string `json:"tags"           binding:"omitempty,max=20,dive,max=50"`
}

type UpdateDeckRequest struct {
	Title          *string  `json:"title"          binding:"omitempty,min=1,max=200"`
	Description    *string  `json:"description"    binding:"omitempty,max=2000"`
	Emoji          *string  `json:"emoji"          binding:"omitempty,max=10"`
	CoverColor     *string  `json:"coverColor"     binding:"omitempty,max=20"`
	Visibility     *string  `json:"visibility"     binding:"omitempty,oneof=public private"`
	CategoryID     *string  `json:"categoryId"`
	Language       *string  `json:"language"       binding:"omitempty,max=10"`
	TargetLanguage *string  `json:"targetLanguage" binding:"omitempty,max=10"`
	Tags           []string `json:"tags"           binding:"omitempty,max=20,dive,max=50"`
}

type DeckService struct {
	db *gorm.DB
}

func NewDeckService(db *gorm.DB) *DeckService {
	return &DeckService{db: db}
}

func (s *DeckService) GetAll(ctx context.Context, filters domain.DeckFilters, viewerID string) ([]DeckResponse, error) {
	pageSize := filters.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	page := filters.Page
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * pageSize

	q := s.db.WithContext(ctx).
		Table("decks d").
		Select(`d.*, u.name as author_name, u.avatar as author_avatar,
			EXISTS(SELECT 1 FROM deck_favorites df WHERE df.deck_id = d.id AND df.user_id = ?) AS is_favorited`, viewerID).
		Joins("JOIN users u ON u.id = d.author_id").
		Where("d.visibility = 'public'")

	if filters.Query != "" {
		q = q.Where("d.title ILIKE ? OR d.description ILIKE ?", "%"+filters.Query+"%", "%"+filters.Query+"%")
	}
	if filters.CategoryID != "" {
		q = q.Where("d.category_id = ?", filters.CategoryID)
	}
	if filters.Language != "" {
		q = q.Where("d.language = ? OR d.target_language = ?", filters.Language, filters.Language)
	}

	switch filters.SortBy {
	case "popular":
		q = q.Order("d.study_count DESC")
	case "rating":
		q = q.Order("d.rating DESC")
	default:
		q = q.Order("d.created_at DESC")
	}

	var rows []DeckResponse
	if err := q.Limit(pageSize).Offset(offset).Scan(&rows).Error; err != nil {
		return nil, err
	}

	if err := s.populateProgress(ctx, rows); err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].IsOwned = rows[i].AuthorID == viewerID
	}
	return rows, nil
}

func (s *DeckService) GetByID(ctx context.Context, id, viewerID string) (*DeckResponse, error) {
	var row DeckResponse
	err := s.db.WithContext(ctx).
		Table("decks d").
		Select(`d.*, u.name as author_name, u.avatar as author_avatar,
			EXISTS(SELECT 1 FROM deck_favorites df WHERE df.deck_id = d.id AND df.user_id = ?) AS is_favorited`, viewerID).
		Joins("JOIN users u ON u.id = d.author_id").
		Where("d.id = ? AND (d.visibility = 'public' OR d.author_id = ?)", id, viewerID).
		First(&row).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}

	rows := []DeckResponse{row}
	if err := s.populateProgress(ctx, rows); err != nil {
		return nil, err
	}
	row.Progress = rows[0].Progress
	row.IsOwned = row.AuthorID == viewerID
	return &row, nil
}

func (s *DeckService) GetMyDecks(ctx context.Context, userID string) ([]DeckResponse, error) {
	var rows []DeckResponse
	err := s.db.WithContext(ctx).
		Table("decks d").
		Select(`d.*, u.name as author_name, u.avatar as author_avatar,
			EXISTS(SELECT 1 FROM deck_favorites df WHERE df.deck_id = d.id AND df.user_id = ?) AS is_favorited`, userID).
		Joins("JOIN users u ON u.id = d.author_id").
		Where("d.author_id = ?", userID).
		Order("d.created_at DESC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	if err := s.populateProgress(ctx, rows); err != nil {
		return nil, err
	}
	for i := range rows {
		rows[i].IsOwned = true
	}
	return rows, nil
}

func (s *DeckService) Create(ctx context.Context, userID string, req CreateDeckRequest) (*DeckResponse, error) {
	deck := domain.Deck{
		ID:             uuid.NewString(),
		AuthorID:       userID,
		Title:          req.Title,
		Description:    req.Description,
		Emoji:          orDefault(req.Emoji, "📚"),
		CoverColor:     orDefault(req.CoverColor, "#4f46e5"),
		Visibility:     orDefault(req.Visibility, "private"),
		CategoryID:     req.CategoryID,
		Language:       req.Language,
		TargetLanguage: req.TargetLanguage,
		Tags:           req.Tags,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&deck).Error; err != nil {
			return err
		}
		return recalcUserStats(ctx, tx, userID)
	})
	if err != nil {
		return nil, err
	}

	return s.GetByID(ctx, deck.ID, userID)
}

func (s *DeckService) Update(ctx context.Context, id, userID string, req UpdateDeckRequest) (*DeckResponse, error) {
	var deck domain.Deck
	if err := s.db.WithContext(ctx).First(&deck, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrNotFound
		}
		return nil, err
	}
	if deck.AuthorID != userID {
		return nil, ErrForbidden
	}

	updates := map[string]any{"updated_at": time.Now()}
	if req.Title != nil {
		updates["title"] = *req.Title
	}
	if req.Description != nil {
		updates["description"] = *req.Description
	}
	if req.Emoji != nil {
		updates["emoji"] = *req.Emoji
	}
	if req.CoverColor != nil {
		updates["cover_color"] = *req.CoverColor
	}
	if req.Visibility != nil {
		updates["visibility"] = *req.Visibility
	}
	if req.CategoryID != nil {
		updates["category_id"] = *req.CategoryID
	}
	if req.Language != nil {
		updates["language"] = *req.Language
	}
	if req.TargetLanguage != nil {
		updates["target_language"] = *req.TargetLanguage
	}
	if req.Tags != nil {
		updates["tags"] = req.Tags
	}

	if err := s.db.WithContext(ctx).Model(&deck).Updates(updates).Error; err != nil {
		return nil, err
	}

	return s.GetByID(ctx, id, userID)
}

func (s *DeckService) Delete(ctx context.Context, id, userID string) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var deck domain.Deck
		if err := tx.First(&deck, "id = ?", id).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrNotFound
			}
			return err
		}
		if deck.AuthorID != userID {
			return ErrForbidden
		}
		if err := tx.Delete(&deck).Error; err != nil {
			return err
		}
		return recalcUserStats(ctx, tx, userID)
	})
}

func (s *DeckService) ToggleFavorite(ctx context.Context, deckID, userID string) (bool, error) {
	var count int64
	s.db.WithContext(ctx).Model(&domain.DeckFavorite{}).
		Where("user_id = ? AND deck_id = ?", userID, deckID).Count(&count)

	if count > 0 {
		err := s.db.WithContext(ctx).
			Delete(&domain.DeckFavorite{}, "user_id = ? AND deck_id = ?", userID, deckID).Error
		return false, err
	}

	err := s.db.WithContext(ctx).
		Create(&domain.DeckFavorite{UserID: userID, DeckID: deckID}).Error
	return true, err
}

func (s *DeckService) populateProgress(ctx context.Context, decks []DeckResponse) error {
	if len(decks) == 0 {
		return nil
	}

	ids := make([]string, len(decks))
	for i, d := range decks {
		ids[i] = d.ID
	}

	type stat struct {
		DeckID       string
		MasteryLevel int
		Count        int
	}
	var stats []stat
	if err := s.db.WithContext(ctx).
		Model(&domain.Card{}).
		Select("deck_id, mastery_level, COUNT(*) as count").
		Where("deck_id IN ?", ids).
		Group("deck_id, mastery_level").
		Scan(&stats).Error; err != nil {
		return err
	}

	index := make(map[string]*domain.DeckProgress, len(decks))
	for i := range decks {
		index[decks[i].ID] = &decks[i].Progress
	}

	for _, st := range stats {
		p := index[st.DeckID]
		if p == nil {
			continue
		}
		p.Total += st.Count
		switch {
		case st.MasteryLevel == 0:
			p.NotStarted += st.Count
		case st.MasteryLevel < 4:
			p.Reviewing += st.Count
		default:
			p.Learned += st.Count
		}
	}

	for i := range decks {
		p := &decks[i].Progress
		if p.Total > 0 {
			p.Percentage = (p.Learned * 100) / p.Total
		}
	}
	return nil
}

func orDefault(val, def string) string {
	if val == "" {
		return def
	}
	return val
}
