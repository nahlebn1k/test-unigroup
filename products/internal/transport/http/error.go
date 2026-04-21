package http

import (
	"errors"
	"net/http"
	"test-unigroup-products/internal/domain"

	"github.com/gin-gonic/gin"
)

const (
	errInvalidRequestBody = "invalid request body"
	errInvalidID          = "id is not a valid uuid"
	errInvalidLastID      = "last_id is not a valid uuid"
	errInvalidLimit       = "limit must be between 1 and 100"
)

var domainErrors = map[error]int{
	domain.ErrProductNotFound:     http.StatusNotFound,
	domain.ErrProductNameRequired: http.StatusBadRequest,
	domain.ErrPriceRequired:       http.StatusBadRequest,
}

func handleError(c *gin.Context, err error) {
	for domainErr, status := range domainErrors {
		if errors.Is(err, domainErr) {
			c.JSON(status, gin.H{"error": err.Error()})
			return
		}
	}
	c.JSON(http.StatusInternalServerError, gin.H{"error": http.StatusText(http.StatusInternalServerError)})
}
