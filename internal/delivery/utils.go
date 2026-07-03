package delivery

import (
	"MoneyFlow/internal/domain"
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
)

func getUserID(c *gin.Context) int64 {
	val, exists := c.Get("userID")
	if !exists {
		return 0
	}
	return val.(int64)
}

func handleError(c *gin.Context, err error) {
	slog.Error("handler error", "err", err)

	if errors.Is(err, domain.ErrNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	} else if errors.Is(err, domain.ErrInvalidInput) {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	} else if errors.Is(err, domain.ErrConflict) {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	} else {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
