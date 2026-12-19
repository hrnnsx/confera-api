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

func (h *AdminHandler) UpdateUserRole(c *gin.Context) {
	var req models.AdminUpdateRoleRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	err := h.AdminService.UpdateUserRole(
		c.Request.Context(),
		req,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "user role updated successfully",
	})
}
