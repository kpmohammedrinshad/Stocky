package handler

import (
	"errors"
	"net/http"

	"stocky/internal/application"
	"stocky/internal/application/usecase"
	"stocky/internal/domain"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	createUserUseCase *usecase.CreateUserUseCase
}

func NewUserHandler(createUserUseCase *usecase.CreateUserUseCase) *UserHandler {
	return &UserHandler{
		createUserUseCase: createUserUseCase,
	}
}

func (h *UserHandler) CreateUser(c *gin.Context) {
	var user domain.User

	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	createdUser, err := h.createUserUseCase.Execute(c.Request.Context(), &user)
	if err != nil {
		switch {
		case errors.Is(err, application.ErrValidation):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
		case errors.Is(err, application.ErrConflict):
			c.JSON(http.StatusConflict, gin.H{
				"error": "email or phone number already exists",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user created successfully",
		"data":    createdUser,
	})
}
