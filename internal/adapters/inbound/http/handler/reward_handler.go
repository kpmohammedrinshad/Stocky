package handler

import (
	"errors"
	"net/http"

	"stocky/internal/application"
	"stocky/internal/application/usecase"
	"stocky/internal/domain"

	"github.com/gin-gonic/gin"
)

type RewardHandler struct {
	createRewardUseCase *usecase.CreateRewardUseCase
}

func NewRewardHandler(createRewardUseCase *usecase.CreateRewardUseCase) *RewardHandler {
	return &RewardHandler{
		createRewardUseCase: createRewardUseCase,
	}
}

func (h *RewardHandler) CreateReward(c *gin.Context) {
	var reward domain.Reward

	if err := c.ShouldBindJSON(&reward); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	createdReward, err := h.createRewardUseCase.Execute(c.Request.Context(), &reward)

	if err != nil {
		if errors.Is(err, application.ErrValidation) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, application.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, application.ErrConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "reward created successfully",
		"data":    createdReward,
	})
}
