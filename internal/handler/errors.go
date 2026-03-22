package handler

import (
	"errors"

	"github.com/gin-gonic/gin"

	"github.com/selamet/vocabkit-api/internal/apperr"
	"github.com/selamet/vocabkit-api/internal/domain"
	"github.com/selamet/vocabkit-api/internal/service"
)

// respondErr maps domain/service sentinel errors to apperr types then delegates
// to apperr.ErrorResponse for consistent HTTP status codes.
func respondErr(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		apperr.ErrorResponse(c, apperr.ErrNotFound)
	case errors.Is(err, service.ErrForbidden):
		apperr.ErrorResponse(c, apperr.ErrForbidden)
	default:
		apperr.ErrorResponse(c, err)
	}
}

// bindErr wraps a ShouldBindJSON error as a 422 ValidationError response.
func bindErr(c *gin.Context, err error) {
	apperr.ErrorResponse(c, &apperr.ValidationError{
		Fields: map[string]string{"body": err.Error()},
	})
}
