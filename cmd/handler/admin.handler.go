package handler

import (
	"confera/cmd/models"
	"confera/cmd/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	AdminService *service.AdminService
}

func (h *AdminHandler) GetUsers(c *gin.Context) {
	var users []models.AdminGetUsersResponse

	users, err := h.AdminService.GetUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to get users",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"users": users,
	})
}
