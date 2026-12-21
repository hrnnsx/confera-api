package handler

import (
	"net/http"

	"confera/cmd/service"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	DashboardService *service.DashboardService
}

func (h *DashboardHandler) GetCommitteeStatistics(c *gin.Context) {
	userID := c.GetString("userID")
	userRole := c.GetString("userRole")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	if userRole != "committee" {
		c.JSON(http.StatusForbidden, gin.H{
			"error": "only committee can access dashboard statistics",
		})
		return
	}

	statistics, err := h.DashboardService.GetCommitteeStatistics(
		c.Request.Context(),
		userID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve dashboard statistics",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"statistics": statistics,
	})
}
