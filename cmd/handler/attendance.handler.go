package handler

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"

	"confera/cmd/models"
	"confera/cmd/service"

	"github.com/gin-gonic/gin"
)

type AttendanceHandler struct {
	AttendanceService *service.AttendanceService
}

func (h *AttendanceHandler) GetMyAttendance(c *gin.Context) {
	userID := c.GetString("userID")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	result, err := h.AttendanceService.GetMyAttendance(
		c.Request.Context(),
		userID,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve attendance",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"attendances": result,
	})
}

func (h *AttendanceHandler) GetEventAttendance(c *gin.Context) {
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || eventID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid event ID",
		})
		return
	}

	userID := c.GetString("userID")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	result, err := h.AttendanceService.GetEventAttendance(
		c.Request.Context(),
		eventID,
		userID,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "event not found",
			})
		case errors.Is(err, models.ErrEventNotOwned):
			c.JSON(http.StatusForbidden, gin.H{
				"error": "you are not allowed to manage this event",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to retrieve event attendance",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"attendances": result,
	})
}

func (h *AttendanceHandler) UpdateAttendance(c *gin.Context) {
	registrationID, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || registrationID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid registration ID",
		})
		return
	}

	var req models.UpdateAttendanceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "attendance status is required",
		})
		return
	}

	userID := c.GetString("userID")

	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	result, err := h.AttendanceService.UpdateAttendance(
		c.Request.Context(),
		registrationID,
		userID,
		req.Status,
	)

	if err != nil {
		switch {
		case errors.Is(err, sql.ErrNoRows):
			c.JSON(http.StatusNotFound, gin.H{
				"error": "registration not found",
			})
		default:
			if err.Error() == "invalid attendance status" {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": err.Error(),
				})
				return
			}

			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to update attendance",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":    "attendance updated successfully",
		"attendance": result,
	})
}
