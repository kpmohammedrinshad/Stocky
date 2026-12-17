package handler

import (
	"errors"
	"net/http"
	"strconv"

	"stocky/internal/application"
	"stocky/internal/application/usecase"

	"github.com/gin-gonic/gin"
)

type PortfolioHandler struct {
	getPortfolioUseCase *usecase.GetPortfolioUseCase
}

func NewPortfolioHandler(uc *usecase.GetPortfolioUseCase) *PortfolioHandler {
	return &PortfolioHandler{
		getPortfolioUseCase: uc,
	}
}

func (h *PortfolioHandler) GetPortfolio(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil || userID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid user ID",
		})
		return
	}

	holdings, err := h.getPortfolioUseCase.Execute(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": holdings,
	})
}
