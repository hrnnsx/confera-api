package handler

import (
	"confera/cmd/models"
	services "confera/cmd/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	AuthService *services.AuthService
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"erorr": err.Error(),
		})
		return
	}

	if err := h.AuthService.Register(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, models.RegisterResponse{
		Message: "Registration successful. Please check your email if confirmation is required.",
	})
}
