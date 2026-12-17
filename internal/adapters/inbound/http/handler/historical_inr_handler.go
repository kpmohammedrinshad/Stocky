package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"stocky/internal/application"
	"stocky/internal/application/usecase"
)

type HistoricalINRHandler struct {
	getHistoricalINRUseCase *usecase.GetHistoricalINRUseCase
}

func NewHistoricalINRHandler(uc *usecase.GetHistoricalINRUseCase) *HistoricalINRHandler {
	return &HistoricalINRHandler{
		getHistoricalINRUseCase: uc,
	}
}

func (h *HistoricalINRHandler) GetHistoricalINR(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user ID",
		})
		return
	}

	history, err := h.getHistoricalINRUseCase.Execute(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": history,
	})
}
