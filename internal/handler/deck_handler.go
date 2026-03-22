package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/selamet/vocabkit-api/internal/domain"
	"github.com/selamet/vocabkit-api/internal/middleware"
	"github.com/selamet/vocabkit-api/internal/service"
)

type DeckHandler struct {
	deckSvc *service.DeckService
}

func NewDeckHandler(deckSvc *service.DeckService) *DeckHandler {
	return &DeckHandler{deckSvc: deckSvc}
}

func (h *DeckHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	filters := domain.DeckFilters{
		Query:      c.Query("q"),
		CategoryID: c.Query("category_id"),
		Language:   c.Query("language"),
		SortBy:     c.Query("sort_by"),
		Page:       page,
		PageSize:   pageSize,
	}

	decks, err := h.deckSvc.GetAll(c.Request.Context(), filters, middleware.GetUserID(c))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, decks)
}

func (h *DeckHandler) GetByID(c *gin.Context) {
	deck, err := h.deckSvc.GetByID(c.Request.Context(), c.Param("id"), middleware.GetUserID(c))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, deck)
}

func (h *DeckHandler) GetMyDecks(c *gin.Context) {
	decks, err := h.deckSvc.GetMyDecks(c.Request.Context(), middleware.GetUserID(c))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, decks)
}

func (h *DeckHandler) Create(c *gin.Context) {
	var req service.CreateDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deck, err := h.deckSvc.Create(c.Request.Context(), middleware.GetUserID(c), req)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, deck)
}

func (h *DeckHandler) Update(c *gin.Context) {
	var req service.UpdateDeckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	deck, err := h.deckSvc.Update(c.Request.Context(), c.Param("id"), middleware.GetUserID(c), req)
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, deck)
}

func (h *DeckHandler) Delete(c *gin.Context) {
	if err := h.deckSvc.Delete(c.Request.Context(), c.Param("id"), middleware.GetUserID(c)); err != nil {
		respondErr(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *DeckHandler) ToggleFavorite(c *gin.Context) {
	favorited, err := h.deckSvc.ToggleFavorite(c.Request.Context(), c.Param("id"), middleware.GetUserID(c))
	if err != nil {
		respondErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"isFavorited": favorited})
}
